// main.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// -------------------------------------------------------------------------
// 1. DATA BLUEPRINTS (Structs)
// -------------------------------------------------------------------------

// SubPrompt represents the new handoff protocol schema added in v1.2.0
type SubPrompt struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// Node represents exactly one item (folder or agent)
type Node struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Type       string      `json:"type"`
	Tags       []string    `json:"tags,omitempty"`
	Content    string      `json:"content,omitempty"`
	SubPrompts []SubPrompt `json:"subPrompts,omitempty"` // NEW: Array of sub-prompts
	Children   []*Node     `json:"children,omitempty"`
}

// --- Request Blueprints ---

type CreateRequest struct {
	Action   string `json:"action"`
	ParentID string `json:"parentId"`
	Type     string `json:"type"`
	Name     string `json:"name"`
}

// NEW: Replaces RenameRequest. Handles both Folder renames and Agent deep-edits.
type UpdateRequest struct {
	ID         string      `json:"id"`
	Type       string      `json:"type"`
	Name       string      `json:"name"`
	Tags       []string    `json:"tags,omitempty"`
	Content    string      `json:"content,omitempty"`
	SubPrompts []SubPrompt `json:"subPrompts,omitempty"`
}

type MoveRequest struct {
	ItemID      string `json:"itemId"`
	NewParentID string `json:"newParentId"`
}

type DeleteRequest struct {
	ID string `json:"id"`
}

// -------------------------------------------------------------------------
// 2. GLOBAL VARIABLES
// -------------------------------------------------------------------------

const dataFile = "../data/data.json" // NEW: Points to the data directory
var dbMutex sync.Mutex

// -------------------------------------------------------------------------
// 3. MAIN SERVER SETUP
// -------------------------------------------------------------------------

func main() {
	http.HandleFunc("/", serveFrontend)

	// API Endpoints
	http.HandleFunc("/api/agents", handleAgents)
	http.HandleFunc("/api/agents/move", handleMove)
	http.HandleFunc("/api/agents/update", handleUpdate) // NEW: Unified update endpoint

	log.Println("Starting interactive server on http://localhost:8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}

func serveFrontend(w http.ResponseWriter, r *http.Request) {
	// NEW: Points to the client directory
	http.ServeFile(w, r, "../client/index.html") 
}

// -------------------------------------------------------------------------
// 4. ROUTE HANDLERS
// -------------------------------------------------------------------------

// handleAgents handles GET (read), POST (create), and DELETE
func handleAgents(w http.ResponseWriter, r *http.Request) {
	dbMutex.Lock()
	defer dbMutex.Unlock()

	rootNode, err := readDB()
	if err != nil {
		http.Error(w, "Failed to read database", http.StatusInternalServerError)
		return
	}

	switch r.Method {

	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rootNode)

	case http.MethodPost:
		var req CreateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		parent := findNode(rootNode, req.ParentID)
		if parent == nil || parent.Type != "folder" {
			http.Error(w, "Parent folder not found", http.StatusBadRequest)
			return
		}

		prefix := "f"
		if req.Type == "agent" {
			prefix = "a"
		}
		newID := fmt.Sprintf("%s_%d", prefix, time.Now().Unix())

		newNode := &Node{
			ID:   newID,
			Name: req.Name,
			Type: req.Type,
		}
		if req.Type == "folder" {
			newNode.Children = []*Node{}
		} else {
            // Initialize empty arrays for new agents to prevent null errors
            newNode.Tags = []string{}
            newNode.SubPrompts = []SubPrompt{}
        }

		parent.Children = append(parent.Children, newNode)

		if err := writeDB(rootNode); err != nil {
			http.Error(w, "Failed to save database", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)

	case http.MethodDelete:
		var req DeleteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		if req.ID == "root" {
			http.Error(w, "Cannot delete root", http.StatusForbidden)
			return
		}

		parent := findParent(rootNode, req.ID)
		if parent == nil {
			http.Error(w, "Item not found", http.StatusNotFound)
			return
		}

		for i, child := range parent.Children {
			if child.ID == req.ID {
				parent.Children = append(parent.Children[:i], parent.Children[i+1:]...)
				break
			}
		}

		if err := writeDB(rootNode); err != nil {
			http.Error(w, "Failed to save database", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleUpdate handles PUT requests for BOTH renaming folders and editing agents
func handleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	dbMutex.Lock()
	defer dbMutex.Unlock()

	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	rootNode, err := readDB()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	target := findNode(rootNode, req.ID)
	if target == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	// 1. Everyone gets their name updated (Folders & Agents)
	target.Name = req.Name

	// 2. ONLY Agents get the deep-data update
	if req.Type == "agent" {
		target.Tags = req.Tags
		target.Content = req.Content
		target.SubPrompts = req.SubPrompts
	}

	if err := writeDB(rootNode); err != nil {
		http.Error(w, "Save error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// handleMove handles PUT requests for Drag and Drop
func handleMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	dbMutex.Lock()
	defer dbMutex.Unlock()

	var req MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	rootNode, err := readDB()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	oldParent := findParent(rootNode, req.ItemID)
	newParent := findNode(rootNode, req.NewParentID)
	if oldParent == nil || newParent == nil || newParent.Type != "folder" {
		http.Error(w, "Invalid move operation", http.StatusBadRequest)
		return
	}

	var itemToMove *Node
	for i, child := range oldParent.Children {
		if child.ID == req.ItemID {
			itemToMove = child
			oldParent.Children = append(oldParent.Children[:i], oldParent.Children[i+1:]...)
			break
		}
	}

	if itemToMove != nil {
		newParent.Children = append(newParent.Children, itemToMove)
	}

	if err := writeDB(rootNode); err != nil {
		http.Error(w, "Save error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// -------------------------------------------------------------------------
// 5. HELPER FUNCTIONS
// -------------------------------------------------------------------------

func readDB() (*Node, error) {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return nil, err
	}
	var root Node
	err = json.Unmarshal(data, &root)
	return &root, err
}

func writeDB(root *Node) error {
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func findNode(node *Node, targetID string) *Node {
	if node.ID == targetID {
		return node
	}
	for _, child := range node.Children {
		if found := findNode(child, targetID); found != nil {
			return found
		}
	}
	return nil
}

func findParent(node *Node, targetID string) *Node {
	for _, child := range node.Children {
		if child.ID == targetID {
			return node
		}
		if found := findParent(child, targetID); found != nil {
			return found
		}
	}
	return nil
}