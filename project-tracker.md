# Agent Database Explorer - Project Tracker

## Version
**Build 1.1.1 (Custom UI Overhaul & API Compliance)**

## Current Status
- **Phase:** Live Read/Write API Integration + UI Polish
- **Data Source:** Go Backend (`/api/agents`)
- **Tech Stack:** HTML5, CSS3 (Tailwind via CDN), Vanilla JavaScript

## Recent Revisions
Replaced synchronous, system-native popups (`prompt()`, `confirm()`, `alert()`) with a custom Promise-based modal system built entirely in HTML/JS. This ensures the application flow behaves asynchronously and the UI maintains strict adherence to the application's active visual theme.

## API Integrations (Active)
All network logic strictly adheres to the established API contract. The UI enforces a single source of truth by re-fetching the entire tree (`init()`) upon receiving a `200 OK` from any mutating endpoint.

1. **Move (Drag & Drop):**
   - **Endpoint:** `PUT /api/agents/move`
   - **Logic:** Posts `{ itemId, newParentId }`. Cyclical drop prevention handled client-side via Custom Modal warning.

2. **Create (Context Menu):**
   - **Endpoint:** `POST /api/agents`
   - **Logic:** Custom async prompt modal. Posts `{ action: "create", parentId, type, name }`. 

3. **Rename (Context Menu):**
   - **Endpoint:** `PUT /api/agents/rename`
   - **Logic:** Custom async prompt modal. Posts `{ id, newName }`.

4. **Delete (Context Menu):**
   - **Endpoint:** `DELETE /api/agents`
   - **Logic:** Custom async confirmation modal (with danger-red styling). Posts `{ id }`. Auto-navigates to `root` if the user deletes their active directory.

## Simplified Component Reference (New)
| Function Name | Purpose | 
| :--- | :--- | 
| `showModal({ options })` | **[NEW]** Instantiates a visually-themed modal overlay. Returns a `Promise` resolving to the user's input (string), confirmation (boolean), or cancellation (`null`/`false`). Eliminates UI thread-blocking. |


## Version
**Build 1.2.0 (Codeviewer IDE & Edit Capabilities)**

## Current Status
- **Phase:** Live Read/Write API Integration + UI Flow Optimization
- **Data Source:** Go Backend (`/api/agents`)
- **Tech Stack:** HTML5, CSS3 (Tailwind via CDN), Vanilla JavaScript

## Recent Revisions
1. **Global Context Dismissal:** Removed buggy inline HTML listeners. The custom right-click context menu now successfully dismisses upon any generic DOM click event, preventing UI overlap and ghost menus.
2. **IDE-Style Codeviewer:** The Agent details drawer has been expanded and styled to resemble a code editor. It features deep-contrast background areas (`bg-codebg`), monospace typography, and dedicated 1-click clipboard copy functions for rapid workflow.
3. **Full Agent Editing:** Users can now click "Edit" within the Agent drawer to modify the Agent's Name, Tags, Main Content, and the newly added Sub-prompts schema array. 
4. **Folder Editing Re-routed:** Selecting "Rename" on an agent via the right-click menu now acts as a shortcut directly into the Agent Drawer Edit view, rather than popping a standalone modal. Folder renaming retains the standard modal behavior.

## Updated Data Schema Reference
*Notice the new `subPrompts` array explicitly structured for handoffs.*
```json
{
  "id": "unique_string",
  "name": "Display Name",
  "type": "folder | agent",
  "children": [], 
  "tags": ["Tag1", "Tag2"],
  "content": "String payload for agent main configuration.",
  "subPrompts": [
      {
          "title": "Handoff Protocol",
          "content": "String payload for this specific scenario."
      }
  ]
}
```

# Agent Database Explorer - Project Tracker

## Version
**Build 1.2.1 (Context Menu Polish)**

## Current Status
- **Phase:** Live Read/Write API Integration + UX Polish
- **Data Source:** Go Backend (`/api/agents`)
- **Tech Stack:** HTML5, CSS3 (Tailwind via CDN), Vanilla JavaScript

## Recent Revisions
1. **Aggressive Context Dismissal:** The custom right-click context menu now binds to a global `mousedown` event instead of a standard `click`. This ensures that even if you click inside input fields, dragging zones, or buttons that halt event propagation, the context menu will instantly and reliably close.
2. **Context-Aware Rendering:** Right-clicking behaves intelligently based on your target:
   - **Targeting an Item (Card):** Displays the full menu (New, Rename, Delete).
   - **Targeting the Workspace (Background):** Dynamically hides "Rename" and "Delete," leaving only the "New Folder" and "New Agent" options to manage the current directory.

## Updated API Endpoints Active
- `GET /api/agents` (Fetch full tree)
- `POST /api/agents` (Create folder/agent)
- `PUT /api/agents/rename` (Rename folder)
- `PUT /api/agents/update` (Edit full agent config)
- `PUT /api/agents/move` (Drag and drop)
- `DELETE /api/agents` (Delete any node)

# Agent Database Explorer - Project Tracker

## Version
**Build 1.3.0 (Responsiveness & QOL Improvements)**

## Current Status
- **Phase:** Live Read/Write API Integration + Responsive Polish
- **Data Source:** Go Backend (`/api/agents`)
- **Tech Stack:** HTML5, CSS3 (Tailwind via CDN), Vanilla JavaScript

## Recent Revisions
1. **Grid Stretch Fix:** Folders and Agents in the same directory no longer stretch vertically to match each other. The layout now correctly respects the natural content height of folders while maintaining the grid structure via the `items-start` flex-box property.
2. **True Mobile Responsiveness:** The UI now scales down effectively for tablets and mobile devices. The permanent sidebar now transitions to an off-canvas overlay with a toggle menu on small screens. The central content grid re-flows dynamically (1 col to 4 cols). 
3. **Theme Persistence:** Theme selections (Botanic, Deep Sea, Tactical) and Mode (Light/Dark) are instantly written to the browser's local cache. New users immediately load into the default (Botanic/Dark), while returning users auto-load their custom setup seamlessly.
4. **Context Menu Move Integration:** A "Move To..." option has been added. Activating it recursively scans the JSON tree, strips out invalid moves (like moving a folder into its own children), and presents a dropdown modal mapping back to the established `PUT /api/agents/move` endpoint.

## Active API Endpoints
- `GET /api/agents` (Fetch full tree)
- `POST /api/agents` (Create folder/agent)
- `PUT /api/agents/rename` (Rename folder)
- `PUT /api/agents/update` (Edit full agent config)
- `PUT /api/agents/move` (Drag and drop OR context menu select)
- `DELETE /api/agents` (Delete any node)