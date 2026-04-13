---
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14]
lastStep: 14
inputDocuments: ['_bmad-output/planning-artifacts/prd.md', 'docs/yashanrest-design.md', 'docs/pg-empowerment/']
---

# UX Design Specification YashanRest

**Author:** Yehui
**Date:** 2026-04-08

---

## Executive Summary

### Project Vision
YashanRest aims to redefine full-stack development on YashanDB by providing a high-performance, AI-native "Zero-Backend-Code" engine. The UX focus is on maximizing developer velocity and making complex database capabilities (Vector, MPP, Physical Multi-tenancy) as easy to consume as standard JSON objects.

### Target Users
- **The Speedster (Frontend Developer):** Needs instant API generation and type safety to build AI-driven features in minutes.
- **The Guardian (Security Architect):** Demands bulletproof physical isolation that is easy to configure and impossible to bypass.
- **The Optimizer (Performance DBA):** Requires full transparency into SQL execution plans directly from the API layer.

### Key Design Challenges
- **Mapping Clarity:** Clearly communicating database schema constraints and RPC signatures through auto-generated REST contracts.
- **Complexity Abstraction:** Hiding the "plumbing" of connection pooling and physical schema routing while maintaining high observability.
- **AI-Native Experience:** Simplifying vector input/output serialization to make "Visual Search" feel like a first-class UI primitive.

### Design Opportunities
- **Context-Aware API Console:** A specialized developer console that shows raw SQL and YashanDB Plan IDs alongside API responses.
- **Instant Type Integration:** A zero-config workflow for syncing database metadata with frontend TypeScript definitions.

## Core User Experience

### Defining Experience
The core experience centers on the "Zero-Code Bridge"—the instantaneous transformation of YashanDB schema into consumable API endpoints. The system must provide a low-friction cycle where database changes are reflected in the development environment without manual configuration.

### Platform Strategy
- **Enhanced API Console (Web):** A high-density, technical dashboard for testing endpoints, viewing YashanDB-specific execution metrics, and managing physical tenant routing.
- **Type-Bridge CLI:** A headless utility for bridging the gap between database metadata and frontend type-safety (TypeScript).

### Effortless Interactions
- **Instant Documentation:** Automatic OpenAPI updates upon DDL changes.
- **Smart Query Builder:** UI-driven construction of YashanDB vector distance queries.
- **Identity Mocking:** Simple UI toggle to switch between JWT roles and tenant schemas for rapid security testing.

### Critical Success Moments
- **The 5-Minute Proof:** From `CREATE VIEW` to functional API response in under 5 minutes.
- **Type-Safe Fluidity:** When VS Code autocompletes YashanDB schema fields in frontend code.
- **DBA-Developer Handshake:** When a developer identifies a database bottleneck via the API layer's execution plan feedback.

### Experience Principles
- **Schema as Truth:** The database definition is the definitive UI specification.
- **Expose the Engine:** Never hide the raw SQL; make the YashanDB "Vinegar" visible through the "Dumpling" skin.
- **Friction Elimination:** Automate every step between "Data Defined" and "Data Consumed."
- **Immutable Isolation:** The mental model of physical multi-tenancy must be intuitive and unbreakable.

## Desired Emotional Response

### Primary Emotional Goals
The primary goal is **Technical Empowerment**. Users should feel a profound sense of "Direct Control" over the data layer. They should perceive YashanRest not as an obstacle, but as a transparent lens that amplifies YashanDB's power.

### Emotional Journey Mapping
- **Discovery:** Hopeful surprise at the "Zero-Code" promise.
- **Usage:** Fluid satisfaction as SQL definitions instantly become functional endpoints.
- **Debugging:** Calm confidence when performance metrics and raw SQL are exposed.
- **Success:** Empowered accomplishment when complex features (like AI search) are delivered in minutes.

### Micro-emotions
- **Trust:** Built through SQL transparency and execution plan visibility.
- **Control:** Maintained via instant schema synchronization and type-safety.
- **Delight:** Triggered by the elimination of repetitive backend boilerplate.

### Design Implications
- **Empowerment →** Provide advanced "Power User" features (SQL hints, parallel settings) in the UI.
- **Control →** Ensure the UI state always matches the YashanDB schema state (No lag).
- **Trust →** Every API response should be linkable to the SQL that generated it.

### Emotional Design Principles
- **No Mystery:** The system should never perform "magic" that the user cannot inspect.
- **Speed as a Feeling:** UI responsiveness must match the 10ms middleware latency target to reinforce the feeling of "Extreme Performance."
- **Safety is Visible:** Visual indicators should confirm which tenant and role are currently active.

## UX Pattern Analysis & Inspiration

### Inspiring Products Analysis
- **Supabase/PostgREST:** The benchmark for "Database-Centric" automation. Their UI emphasizes the directness of data access.
- **Hasura Console:** Excellent at visualizing relational complexity and providing an interactive playground for schema exploration.
- **Vercel/Stripe API Docs:** Setting the gold standard for developer-centric documentation—high density, integrated testing, and instant copy-paste code snippets.

### Transferable UX Patterns
- **Side-by-Side Schema Sync:** A split-view interface showing YashanDB DDL on one side and the resulting REST contract on the other.
- **Visual Vector Result Cards:** Specialized UI components for previewing vector similarity search results within the API console.
- **SQL Traceability Overlay:** A non-intrusive overlay that shows exactly which SQL statement was triggered by an API test call.

### Anti-Patterns to Avoid
- **"The Hidden Engine":** Avoiding UIs that mask SQL complexity entirely, which leads to developer distrust and debugging friction.
- **Manual Mapping Fatigue:** Steering away from any UX that requires manual field-by-field configuration for standard CRUD.
- **Static Documentation:** Avoiding "Out-of-Sync" docs; the API specification must be a living reflection of the database state.

### Design Inspiration Strategy
- **What to Adopt:** The "API Playground" philosophy where testing endpoints is the primary entry point for developers.
- **What to Adapt:** Enhance the traditional Swagger UI with YashanDB-specific metrics (Plan IDs, LSC engine hits) to empower the Performance DBA.
- **What to Avoid:** Heavy multi-step wizards. The UX should feel like a "Fast-Path" rather than a "Guided Setup."

## Design System Foundation

### 1.1 Design System Choice
The project will utilize **Shadcn UI** (built on Radix UI and Tailwind CSS) as the primary visual and component foundation.

### Rationale for Selection
- **Developer-Centric Aesthetic:** Shadcn UI is the current standard for modern developer tools (like Vercel, Supabase), providing a high-density, professional look that appeals to our target audience.
- **Extreme Customizability:** Since we need specialized components for SQL profiling and Vector results, Shadcn's "Copy-and-Paste" architecture allows us to modify component internals without library bloat.
- **Performance:** Its headless nature ensures minimal runtime overhead, aligning with our 10ms latency goal for the overall system perception.

### Implementation Approach
- **Framework:** React + Tailwind CSS.
- **Theme:** A "Modern Dark" primary theme with high-contrast accent colors (e.g., Electric Blue or Cyber Green) to highlight YashanDB-specific metrics and SQL syntax.
- **Typography:** Monospaced fonts (e.g., JetBrains Mono) will be treated as a first-class citizen for all data-heavy views.

### Customization Strategy
- **SQL Primitives:** Create a custom suite of "Yashan-aware" components (e.g., `<YashanPlanViewer>`, `<VectorDistanceScore>`) that extend Shadcn's basic patterns.
- **Density Overrides:** Adjust Tailwind spacing tokens to ensure the UI feels like a "Professional Dashboard" rather than a standard marketing website.

## 2. Core User Experience

### 2.1 Defining Experience
The defining experience of YashanRest is the **"Instant Metadata Reflection."** It is the seamless transition from database DDL execution to a functional, documented REST endpoint. This "Zero-Gap" interaction makes the database feel like a live application engine rather than a static storage layer.

### 2.2 User Mental Model
Users should shift from a "Layered Development" model (DB -> Server -> Frontend) to a **"Direct Driver"** model. In this mental model, the developer "drives" the YashanDB kernel through the REST protocol, treating YashanRest as a transparent transmission fluid rather than a complex intermediary.

### 2.3 Success Criteria
- **Latency Perception:** Reflection of schema changes must feel instantaneous (< 1s).
- **Zero Configuration:** 100% of standard YashanDB tables and views must be accessible without manual endpoint mapping.
- **Traceability:** Every successful API call must be accompanied by the raw SQL and execution plan metadata to reinforce trust.

### 2.4 Novel UX Patterns
- **The "SQL-API Mirror":** A synchronized split-view that visualizes the mapping between REST query parameters and YashanDB SQL clauses in real-time.
- **Vector-Visualizer:** A specialized UI component that renders vector search results as a visual similarity set rather than raw floating-point arrays.

### 2.5 Experience Mechanics
1. **Detection:** System performs continuous, low-overhead introspection of YashanDB schemas.
2. **Notification:** UI signals new or modified endpoints via non-intrusive status indicators in the sidebar.
3. **Exploration:** Developer interacts with the "SQL-API Mirror" to understand how their filters (e.g., `gt.100`) translate to YashanDB predicates.
4. **Insights:** Post-execution, the UI exposes the **"Yashan Intelligence Panel,"** showing the specific LSC engine path taken for the query.

## 3. Visual Design Foundation

### Color System
- **Theme:** Primary "Black Kernel" dark mode using Shadcn default dark variables as base.
- **Brand Accent:** **Cyber Cyan** (`#06b6d4`) for primary actions and data highlighting.
- **Secondary:** **Slate Grey** for structural borders and UI scaffolding.
- **Semantic Mappings:**
  - **Success:** Emerald Green (`#10b981`) for successful query execution.
  - **Performance Alert:** Amber (`#f59e0b`) for slow execution plans.
  - **Error:** Rose Red (`#f43f5e`) for DDL or Auth failures.

### Typography System
- **Primary Typeface:** **Inter** (UI controls, labels, navigation).
- **Hardcore Monospace:** **JetBrains Mono** (The default for all SQL, JSON payloads, and Plan metadata).
- **Scale:** High contrast between technical metadata (small, dense) and primary headers.

### Spacing & Layout Foundation
- **Base Unit:** 4px grid.
- **Density:** **High-Density Compact**. Spacing between table rows and navigation items will be minimized to maximize information visibility for Alex and David.
- **Grid Strategy:** 12-column flex grid with sticky sidebars for schema exploration.

### Accessibility Considerations
- **Contrast:** AA compliance for all code-heavy views.
- **Colorblind Support:** Use distinct icons (e.g., checkmarks, warning triangles) alongside semantic colors for status feedback.

## 4. Design Direction Decision

### Design Directions Explored
We explored three distinct visual and structural paths:
- **A: Hardcore Kernel** (Information density focused)
- **B: Velocity Dashboard** (Card-based productivity focused)
- **C: Smart Mirror** (Symmetry and alignment focused)

### Chosen Direction
**Direction C: Smart Mirror** was selected as the definitive visual and structural approach.

### Design Rationale
Direction C reinforces the "Database-Centric" paradigm. By placing the YashanDB schema definition side-by-side with the resulting REST API, the system eliminates the cognitive gap between backend logic and frontend consumption.

### Implementation Approach
- **The 6/4 Split:** The primary interface will implement a persistent split-screen layout with a **60:40 ratio**. 
  - **The 60% Pane (Primary):** Dedicated to YashanDB introspection, DDL visualization, and SQL authoring.
  - **The 40% Pane (Secondary):** Dedicated to the REST API documentation, endpoint testing, and JSON result visualization.
- **Bi-directional Linking:** Hovering over a database column in the left pane will highlight its corresponding JSON property in the right pane.
- **Sync Visualizer:** Use a "Connection Line" or "Flow Animation" to indicate real-time metadata reflection during DDL updates.

## 5. User Journey Flows

### Alex's Rapid Deployment Flow (The 5-Minute Proof)
This flow focuses on minimizing the "Cycle Time" between database design and API consumption.
- **Key UI Interaction:** The "SQL-API Mirror" automatically centers on the newly created object.
- **Optimization:** Instant "Copy as Fetch" button to get Alex into his code faster.

### Jerry's Security Configuration Flow (Bulletproof Isolation)
This flow ensures that security policies are not just configured, but verified.
- **Key UI Interaction:** A "Identity Mocking" toggle that allows Jerry to simulate different JWT claims without leaving the dashboard.
- **Optimization:** Visual indicator showing the active "Physical Schema" target for the current mock session.

### David's Performance Analysis Flow (Transparency)
This flow bridges the gap between high-level REST calls and low-level database execution.
- **Key UI Interaction:** "SQL Traceability" link on every API response card.
- **Optimization:** Direct visualization of the YashanDB execution plan tree within the dashboard.

### Flow Optimization Principles
- **Value Proximity:** Bring the "Result" (JSON/Success) as close to the "Action" (SQL Define) as possible.
- **Metadata Context:** Always show the YashanDB context (Role, Schema, Plan) to eliminate guesswork.
- **Fail Gracefully:** DDL or Auth errors should be mapped to human-readable suggestions (e.g., "Missing SELECT privilege on View X").

## 6. Component Strategy

### Design System Components
We will heavily rely on **Shadcn UI** for all administrative and standard data entry components:
- **Navigation:** `Sidebar` for database schema browsing.
- **Feedback:** `Toast` for DDL sync status; `Skeleton` for query loading.
- **Data Display:** `Data Table` for standard YashanDB result sets.

### Custom Components
Specialized components built using Shadcn primitives but containing YashanDB-specific logic:

#### 1. SQL-API Mirror Pane (`<SQLMirror>`)
- **Anatomy:** A persistent 60/40 split-screen container with synchronized scrolling and bi-directional field highlighting.
- **Interaction:** One-click "Apply DDL" button integrated into the SQL pane.

#### 2. Yashan Intelligence Panel (`<YashanInsights>`)
- **Purpose:** Exposes kernel-level metrics (Plan ID, LSC hit rate) alongside API responses.
- **Visuals:** High-density monospace typography; color-coded execution times (Green < 100ms, Amber > 500ms).

#### 3. Vector Simulation Module (`<VectorSimulator>`)
- **Purpose:** Simplifies constructing complex vector similarity search queries.
- **Feature:** Interactive prompt for entering embedding arrays or using sample presets.

### Implementation Roadmap
- **Phase 1 (MVP):** `<SQLMirror>`, `<YashanInsights Brief>`, and `Identity Switcher`.
- **Phase 2 (Growth):** `YashanPlanTree` visualizer and `Type-Bridge CLI` clipboard.
- **Phase 3 (Vision):** `AI-Optimizer` overlay and `CDC-Stream` dashboard.

## 7. UX Consistency Patterns

### 7.1 Action Hierarchy
- **Primary Actions:** Use `Cyber Cyan` fill. Reserved for "Kernel-driving" actions (Apply, Run, Execute).
- **Destructive Actions:** Require a secondary confirmation dialog with a 2-second delay on the "Confirm" button to prevent accidental Schema drops.

### 7.2 Feedback & Messaging
- **DDL Sync State:** Use a persistent "Syncing" spinner in the status bar during metadata introspection. Upon completion, use a transient Toast: "Schema Reflected Successfully."
- **Error Transparency:** Database errors (ORA/Yashan codes) must be rendered in a specialized `<ErrorCodeCard>` that includes a "Search in Docs" link.

### 7.3 Data & Code Presentation
- **The "Mirror" Rule:** Any code block representing a YashanDB object must use `JetBrains Mono` and include a "View Schema Definition" action.
- **Copy-Safe Formatting:** JSON responses are automatically pretty-printed and include a "Copy as TS Interface" shortcut.

### 7.4 Global Context Awareness
- **Environment Indicator:** A 2px top border color-coded by environment (Production: Red, Staging: Amber, Development: Cyan) to prevent cross-environment execution errors.
- **Active Role Badge:** Always display the current `SET ROLE` identity next to the user profile.

## 8. Responsive Design & Accessibility

### 8.1 Responsive Strategy
YashanRest follows a **Desktop-First** strategy optimized for productivity.
- **Desktop (Main):** Persistent 60/40 "Smart Mirror" layout with multi-window capabilities.
- **Mobile/Tablet (Companion):** Switches to a "Read-Only Dashboard" mode. Edit functionality is minimized; focus shifts to monitoring active API logs and YashanDB kernel health.

### 8.2 Breakpoint Strategy
- **Compact (< 768px):** Single-pane view. Users navigate via a bottom-sheet for Schema selection.
- **Balanced (768px - 1279px):** Collapsible sidebar. SQL and API panes switch to a Tabbed interface.
- **Expanded (> 1280px):** Permanent 6/4 split screen with full metadata introspection.

### 8.3 Accessibility Strategy (WCAG AA)
- **Keyboard-First Navigation:** Mandatory focus rings and semantic HTML. Shortcuts: `Ctrl+Enter` (Run), `Ctrl+S` (Apply DDL), `Ctrl+K` (Search API).
- **High-Contrast Monospace:** All monospaced content must maintain a contrast ratio of at least 4.5:1 against the dark background.
- **Screen Reader Support:** Auto-generated API documentation must include semantic ARIA roles for Methods (GET/POST) and Status codes.

### 8.4 Implementation Guidelines
- **Focus Management:** Ensure focus is trapped within Modals (e.g., destructive drop confirmation) and returns to the triggering element upon closure.
- **Visual-only Cues:** Status icons (Success/Warning) must be accompanied by distinct shapes or text labels to support colorblind developers.
