# PrimitiveLayers — Product Requirements Document

> **Framework for shipping agent-configurable software — primitives that users and agents can compose**

| Field | Value |
|---|---|
| **Product** | PrimitiveLayers |
| **Version** | 1.0.0-draft |
| **Status** | Draft |
| **Author** | Product Team |
| **Last Updated** | 2025-07 |
| **Startup Score** | 8.0 / 10 |
| **YC Categories** | Dynamic Software Interfaces · Software for Agents |

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Problem Statement](#2-problem-statement)
3. [Target Users & Personas](#3-target-users--personas)
4. [User Stories & Use Cases](#4-user-stories--use-cases)
5. [Competitive Analysis](#5-competitive-analysis)
6. [Solution Architecture](#6-solution-architecture)
7. [Core Features & Requirements](#7-core-features--requirements)
8. [Primitive Definition Specification](#8-primitive-definition-specification)
9. [Agent Discovery Protocol](#9-agent-discovery-protocol)
10. [Composition Engine](#10-composition-engine)
11. [SDK Design](#11-sdk-design)
12. [CLI Tool Design](#12-cli-tool-design)
13. [Data Model](#13-data-model)
14. [API Design](#14-api-design)
15. [Reference Implementations](#15-reference-implementations)
16. [Non-Functional Requirements](#16-non-functional-requirements)
17. [Tech Stack Recommendations](#17-tech-stack-recommendations)
18. [Security Model](#18-security-model)
19. [Testing Framework](#19-testing-framework)
20. [Milestones & Phases](#20-milestones--phases)
21. [Success Metrics & KPIs](#21-success-metrics--kpis)
22. [Risks & Mitigations](#22-risks--mitigations)
23. [Open Questions & Glossary](#23-open-questions--glossary)

---

## 1. Executive Summary

### 1.1 Vision

PrimitiveLayers envisions a world where software is no longer delivered as fixed, monolithic interfaces but as **composable primitive sets** that both human users and AI agents can discover, recombine, and personalize in real time. We are building the foundational infrastructure layer that makes "primitive-first software" a practical, shippable reality.

### 1.2 Mission

To provide developers with a complete framework — SDK, protocol, runtime, CLI, and registry — for defining, publishing, and serving machine-readable software primitives that agent clients can compose into bespoke interfaces on behalf of their users.

### 1.3 Elevator Pitch

> Coding agents are good enough for users to be their own forward-deployed engineers — but no toolchain exists for software companies to ship composable primitives that agents can safely reconfigure. **PrimitiveLayers is the developer framework that makes primitive-first software buildable**: define primitives with machine-readable schemas, let agent clients discover and compose them via a standard protocol, and ship breaking-change-safe updates with confidence. Think of it as "OpenAPI for composable UI and business logic."

### 1.4 Key Value Propositions

| Stakeholder | Value |
|---|---|
| **SaaS Developers** | Ship software that agents can personalize without forward-deployed engineers |
| **Agent Developers** | Standard protocol to discover and compose any PrimitiveLayers-enabled app |
| **Enterprise Admins** | Governance, compliance, and control over which compositions are allowed |
| **End Users** | Software that molds itself to their workflows through their AI agent |

### 1.5 Business Model Summary

| Tier | Price | Features |
|---|---|---|
| **Open Source** | Free (MIT) | SDK, CLI, runtime, protocol spec |
| **Hosted Registry** | $50–$200/month | Primitive publishing, version management, analytics |
| **Enterprise** | $50K+/year | Private registries, compliance tooling, SSO, audit logs |

---

## 2. Problem Statement

### 2.1 The Paradigm Shift

Ankit Gupta's (YC) "Dynamic Software Interfaces" thesis identifies a fundamental transition: AI coding agents have reached sufficient capability that users can effectively become their own forward-deployed engineers. This means software companies can no longer assume a fixed interface will serve all users — instead, they must provide **composable building blocks** that agents and users reshape to fit specific workflows.

### 2.2 Current Pain Points

#### 2.2.1 For Software Companies

| Pain Point | Description |
|---|---|
| **No primitive abstraction model** | No standard way to define what a "primitive" is. Components, widgets, and APIs are all designed for human consumption, not agent composition. |
| **No machine-readable composability semantics** | Existing component libraries (React, Web Components) define visual properties but not composition constraints, intent declarations, or data flow contracts in a way agents can reason about. |
| **No discovery protocol** | Agent clients have no standard way to ask: "What primitives does this application offer? Which can combine with which? What data do they need?" |
| **Breaking changes are unmanageable** | When primitives evolve, there is no automated way to check whether existing agent-composed interfaces still work. |
| **Forward-deployed engineering is expensive** | Companies hire solutions engineers at $150K–$300K/year to customize software for enterprise clients. Primitives could automate 80% of this work. |

#### 2.2.2 For Agent Developers

| Pain Point | Description |
|---|---|
| **Every app is a bespoke integration** | Agents must be hand-coded to interact with each application's unique API surface. |
| **No composition safety guarantees** | Agents cannot know whether combining two UI components will produce a valid interface. |
| **No semantic understanding of capabilities** | Agents see API endpoints but cannot reason about what a software component *does* at the intent level. |

#### 2.2.3 For End Users

| Pain Point | Description |
|---|---|
| **One-size-fits-all interfaces** | Users are stuck with the interface the developer shipped, even when their workflow demands a fundamentally different layout. |
| **Customization requires engineering** | Any non-trivial customization requires filing a feature request or hiring a developer. |
| **Agent reconfiguration is fragile** | When agents do modify interfaces (e.g., browser extensions, userscripts), the result breaks on every app update. |

### 2.3 Root Cause Analysis

```
┌─────────────────────────────────────────────────┐
│         Root Cause: No Primitive Contract        │
│                                                  │
│   Software today ships COMPILED INTERFACES       │
│   not COMPOSABLE PRIMITIVES                      │
│                                                  │
│   ┌──────────────┐    ┌───────────────────────┐  │
│   │ No schema    │    │ No discovery protocol │  │
│   │ for what a   │    │ for agents to find    │  │
│   │ primitive IS │    │ and compose them      │  │
│   └──────┬───────┘    └───────────┬───────────┘  │
│          │                        │              │
│          ▼                        ▼              │
│   ┌──────────────┐    ┌───────────────────────┐  │
│   │ No version   │    │ No composition        │  │
│   │ compat check │    │ constraint solver     │  │
│   └──────────────┘    └───────────────────────┘  │
└─────────────────────────────────────────────────┘
```

### 2.4 Market Opportunity

- **TAM**: $47B (developer tools + enterprise customization market)
- **SAM**: $8B (composable software infrastructure, agent tooling)
- **SOM**: $200M (early adopter SaaS companies + agent framework developers)
- **Growth Driver**: Every SaaS company will need to ship agent-configurable software within 3–5 years or lose to competitors who do.

---

## 3. Target Users & Personas

### 3.1 Persona 1: SaaS Developer ("The Primitive Publisher")

| Attribute | Details |
|---|---|
| **Name** | Maya Chen |
| **Role** | Senior Frontend Engineer at a B2B SaaS company (50–500 employees) |
| **Experience** | 5+ years; proficient in TypeScript, React; familiar with design systems |
| **Goals** | Ship primitives that agents can compose; reduce support tickets from enterprise clients demanding custom UIs; eliminate need for forward-deployed engineers |
| **Frustrations** | Enterprise clients demand bespoke interfaces. Every customization is a one-off branch. Component library is designed for human developers, not agent consumption. |
| **Tech Stack** | TypeScript, React/Next.js, Tailwind, GraphQL |
| **Success Criteria** | Can define a primitive set for their product in < 1 day; agents can compose valid UIs; zero breaking-change regressions after updates |

### 3.2 Persona 2: Agent Developer ("The Composer")

| Attribute | Details |
|---|---|
| **Name** | Raj Patel |
| **Role** | AI Agent Engineer at an agent framework company or independent developer |
| **Experience** | 3+ years in LLM tooling; familiar with MCP, function calling, tool-use patterns |
| **Goals** | Build agents that can reconfigure any PrimitiveLayers-enabled app for specific user workflows; support multiple applications through one protocol |
| **Frustrations** | Every SaaS app requires a custom integration. No standard way to discover what an app can do. Compositions break silently when apps update. |
| **Tech Stack** | Python, TypeScript, LangChain/Vercel AI SDK, MCP clients |
| **Success Criteria** | Can connect agent to any PrimitiveLayers app and discover/compose primitives within minutes; compositions are validated before rendering |

### 3.3 Persona 3: Enterprise Admin ("The Governor")

| Attribute | Details |
|---|---|
| **Name** | Sarah Kim |
| **Role** | IT Director at a Fortune 500 company |
| **Experience** | 10+ years in enterprise IT; manages developer platforms and compliance |
| **Goals** | Control which primitives agents can access; audit all compositions; ensure compliance with security policies; manage private primitive registries |
| **Frustrations** | Shadow AI — agents reconfiguring software without IT approval. No audit trail for agent-driven changes. Compliance requirements (SOC2, HIPAA) make agent customization risky. |
| **Tech Stack** | Okta/Azure AD, Terraform, internal platforms |
| **Success Criteria** | Can define composition policies, audit all agent actions, restrict primitives by role/team, maintain compliance |

### 3.4 Persona 4: End User ("The Beneficiary")

| Attribute | Details |
|---|---|
| **Name** | Alex Rivera |
| **Role** | Product Manager at a mid-size tech company |
| **Experience** | Non-technical; uses AI coding agents daily for personal tooling |
| **Goals** | Tell their AI agent "reorganize my dashboard to show only sprint metrics" and have it actually work |
| **Frustrations** | Software can't be customized without filing Jira tickets. Agents can only do surface-level changes (theming, hiding elements). |
| **Success Criteria** | Agent can safely reconfigure their tools in real-time without breaking anything |

---

## 4. User Stories & Use Cases

### 4.1 User Stories

#### Epic 1: Primitive Definition

| ID | Story | Priority |
|---|---|---|
| US-1.1 | As a SaaS developer, I want to define a UI primitive with a machine-readable schema so that agents can understand its inputs, outputs, and purpose. | P0 |
| US-1.2 | As a SaaS developer, I want to declare composition constraints on my primitives so that agents cannot combine them in invalid ways. | P0 |
| US-1.3 | As a SaaS developer, I want to add intent declarations to my primitives so that agents understand what each primitive *does* semantically. | P0 |
| US-1.4 | As a SaaS developer, I want to define business logic primitives (not just UI) so that agents can compose both interface and behavior. | P1 |
| US-1.5 | As a SaaS developer, I want to version my primitives with semver so that agents know which versions are compatible. | P0 |

#### Epic 2: Agent Discovery & Composition

| ID | Story | Priority |
|---|---|---|
| US-2.1 | As an agent developer, I want to query a PrimitiveLayers-enabled app to enumerate all available primitives so that my agent can decide which ones to use. | P0 |
| US-2.2 | As an agent developer, I want to query the composability constraints so that my agent only proposes valid compositions. | P0 |
| US-2.3 | As an agent developer, I want to submit a proposed composition and receive validation feedback so that I can fix errors before rendering. | P0 |
| US-2.4 | As an agent developer, I want to receive the rendered result of a composition so that I can present it to the user. | P1 |
| US-2.5 | As an agent developer, I want to subscribe to primitive updates so that my agent can adapt compositions when primitives change. | P1 |

#### Epic 3: Developer Tooling

| ID | Story | Priority |
|---|---|---|
| US-3.1 | As a SaaS developer, I want a CLI command to scaffold a new primitive project so that I can start quickly. | P0 |
| US-3.2 | As a SaaS developer, I want to validate my primitive definitions locally before publishing so that I catch errors early. | P0 |
| US-3.3 | As a SaaS developer, I want to simulate agent compositions against my primitives so that I can test how agents will use my software. | P1 |
| US-3.4 | As a SaaS developer, I want to generate a compatibility matrix showing which primitives can combine so that I can review composability. | P1 |
| US-3.5 | As a SaaS developer, I want to publish primitive sets to a registry so that agent developers can discover them. | P1 |

#### Epic 4: Governance & Enterprise

| ID | Story | Priority |
|---|---|---|
| US-4.1 | As an enterprise admin, I want to restrict which primitives agents can access by role so that I maintain security boundaries. | P1 |
| US-4.2 | As an enterprise admin, I want an audit log of all agent compositions so that I can review what changes were made and by whom. | P1 |
| US-4.3 | As an enterprise admin, I want to host a private primitive registry so that internal primitives are not exposed publicly. | P2 |
| US-4.4 | As an enterprise admin, I want to define composition policies (e.g., "no agent can compose primitives from different security tiers") so that compliance is enforced. | P2 |

### 4.2 End-to-End Scenarios

#### Scenario 1: Agent Reconfigures a Dashboard

**Actors**: End User (Alex), AI Agent, Dashboard SaaS Application

**Preconditions**: The dashboard app has been built with PrimitiveLayers. Primitives include: `MetricCard`, `TimeSeriesChart`, `DataTable`, `FilterBar`, `Layout.Grid`, `Layout.Stack`.

**Flow**:

```
1. Alex tells their agent: "Show me only the sprint velocity chart
   and open bug count. Stack them vertically."

2. Agent queries the dashboard app's discovery endpoint:
   GET /.well-known/primitivelayers/discover

3. App responds with primitive manifest:
   {
     "primitives": [
       { "id": "metric-card", "intent": "display-single-metric", ... },
       { "id": "timeseries-chart", "intent": "display-time-data", ... },
       { "id": "data-table", "intent": "display-tabular-data", ... },
       { "id": "filter-bar", "intent": "filter-data-source", ... },
       { "id": "layout-grid", "intent": "arrange-children-grid", ... },
       { "id": "layout-stack", "intent": "arrange-children-stack", ... }
     ]
   }

4. Agent constructs a composition:
   {
     "root": "layout-stack",
     "children": [
       {
         "primitive": "timeseries-chart",
         "config": { "metric": "sprint_velocity", "range": "current_sprint" }
       },
       {
         "primitive": "metric-card",
         "config": { "metric": "open_bug_count" }
       }
     ]
   }

5. Agent submits composition to validation endpoint:
   POST /.well-known/primitivelayers/compose/validate

6. App validates:
   - layout-stack CAN contain timeseries-chart ✓
   - layout-stack CAN contain metric-card ✓
   - timeseries-chart.config.metric is valid enum ✓
   - metric-card.config.metric is valid enum ✓
   → Response: { "valid": true }

7. Agent submits composition for rendering:
   POST /.well-known/primitivelayers/compose/render

8. App returns rendered interface (HTML/JSON/WebComponent)

9. Alex sees a vertically stacked dashboard with only the sprint
   velocity chart and open bug count.
```

**Postconditions**: Alex's view is updated. The original dashboard is unchanged for other users. The composition is logged in the audit trail.

---

#### Scenario 2: Email Client Morphs into Task List

**Actors**: End User, AI Agent, Email SaaS Application

**Preconditions**: Email app ships PrimitiveLayers primitives: `EmailList`, `EmailDetail`, `ComposePane`, `ThreadView`, `TaskExtractor`, `TaskList`, `CalendarView`, `ContactGraph`, `Layout.Split`, `Layout.Tabs`.

**Flow**:

```
1. User tells agent: "I don't want to see emails right now.
   Extract all action items from my unread emails and show
   them as a task list."

2. Agent discovers primitives via the discovery protocol.

3. Agent identifies:
   - TaskExtractor: intent = "extract-tasks-from-data"
   - TaskList: intent = "display-task-items"
   These can compose (TaskExtractor → TaskList via data pipe).

4. Agent constructs composition:
   {
     "root": "layout-stack",
     "children": [
       {
         "primitive": "task-extractor",
         "config": {
           "source": "email-inbox",
           "filter": "unread",
           "output_binding": "extracted_tasks"
         }
       },
       {
         "primitive": "task-list",
         "config": {
           "data_binding": "extracted_tasks",
           "sortable": true,
           "checkable": true
         }
       }
     ],
     "data_pipes": [
       {
         "from": { "primitive": "task-extractor", "port": "tasks" },
         "to": { "primitive": "task-list", "port": "items" }
       }
     ]
   }

5. Validation confirms:
   - task-extractor output type (Task[]) matches task-list input type ✓
   - task-extractor can be child of layout-stack ✓
   - task-list can receive data-pipe from task-extractor ✓

6. Composition is rendered. User sees a task list of action items
   extracted from their unread emails.
```

---

#### Scenario 3: Enterprise Admin Restricts Agent Capabilities

**Actors**: Enterprise Admin (Sarah), Composition Policy Engine

**Preconditions**: Company uses a PrimitiveLayers-enabled CRM with primitives across multiple security tiers: `CustomerList` (tier: internal), `RevenueChart` (tier: confidential), `ExportCSV` (tier: restricted).

**Flow**:

```
1. Sarah defines a composition policy in the admin console:
   {
     "policy_id": "no-cross-tier-composition",
     "rules": [
       {
         "rule": "deny",
         "condition": "composition contains primitives from
                       different security_tiers",
         "message": "Cannot compose primitives across security tiers"
       },
       {
         "rule": "deny",
         "condition": "agent_role != 'admin' AND
                       primitive.tier == 'restricted'",
         "message": "Only admin agents can use restricted primitives"
       }
     ]
   }

2. An employee's agent attempts to compose RevenueChart + ExportCSV.

3. The composition engine evaluates policies:
   - RevenueChart.tier = "confidential"
   - ExportCSV.tier = "restricted"
   - Rule 1: different tiers → DENY
   → Response: { "valid": false, "violations": [...] }

4. Agent receives the denial and explains to the user why the
   composition was blocked.

5. Sarah sees the blocked attempt in the audit log.
```

---

## 5. Competitive Analysis

### 5.1 Landscape Overview

No direct competitor exists that addresses the full problem space of agent-configurable primitive-first software. However, adjacent technologies address parts of the problem:

```
                        Agent-Aware
                            ▲
                            │
              PrimitiveLayers
              (target position)
                            │
         Vercel AI SDK ●    │
                            │
    MCP ●                   │
                            │
 ──────────────────────────────────────────► Composable
    Component                                Architecture
    Libraries                │
                            │
    shadcn/ui ●   Lit ●    │
                            │
    Stencil ●              │
                            │
    Web Components ●       │
                            │
    Module Federation ●    │
                            ▼
                     NOT Agent-Aware
```

### 5.2 Feature Comparison Matrix

| Feature | Web Components | Stencil | Lit | shadcn/ui | Vercel AI SDK | MCP | Module Federation | **PrimitiveLayers** |
|---|---|---|---|---|---|---|---|---|
| Machine-readable schema | ✗ | Partial (TS types) | Partial (TS types) | ✗ | ✗ | ✓ (tool schemas) | ✗ | **✓ Full** |
| Intent declarations | ✗ | ✗ | ✗ | ✗ | ✗ | ✓ (tool desc) | ✗ | **✓ Full** |
| Composition constraints | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | **✓ Full** |
| Agent discovery protocol | ✗ | ✗ | ✗ | ✗ | ✗ | ✓ (tools/list) | ✗ | **✓ Full** |
| Composition validation | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | **✓ Full** |
| Version compat checking | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | Partial | **✓ Full** |
| UI primitives | ✓ | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | **✓** |
| Business logic primitives | ✗ | ✗ | ✗ | ✗ | ✓ (tools) | ✓ (tools) | ✗ | **✓** |
| Framework agnostic | ✓ | ✓ | ✓ | ✗ (React) | ✗ (JS) | ✓ | ✓ | **✓** |
| CLI tooling | ✗ | ✓ | ✗ | ✓ | ✗ | ✗ | ✗ | **✓ Full** |
| Registry/ecosystem | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | **✓** |
| Enterprise governance | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | **✓** |
| Sandboxing | Shadow DOM | Shadow DOM | Shadow DOM | ✗ | ✗ | Process isolation | ✗ | **✓ Multi-layer** |

### 5.3 Detailed Competitor Analysis

#### 5.3.1 Web Components (Native)

- **What it is**: Browser-native APIs (Custom Elements, Shadow DOM, HTML Templates) for encapsulated, reusable UI components.
- **Strengths**: Zero dependencies, framework-agnostic, true encapsulation, native browser support.
- **Weaknesses**: No composition semantics beyond DOM nesting. No machine-readable schemas for agent consumption. No intent model. Verbose boilerplate.
- **PrimitiveLayers relationship**: PrimitiveLayers can *use* Web Components as a rendering target. Web Components become the runtime instantiation of primitives, but PrimitiveLayers adds the schema, discovery, composition, and validation layers on top.

#### 5.3.2 Stencil

- **What it is**: A compiler that outputs optimized Web Components from TypeScript/JSX with framework wrappers.
- **Strengths**: TypeScript-first, auto-generates React/Vue/Angular wrappers, SSR support, lazy loading.
- **Weaknesses**: Designed for human developers, not agent composition. No discovery protocol. No composition constraints.
- **PrimitiveLayers relationship**: Stencil could serve as a build target for PrimitiveLayers UI primitives. The PrimitiveLayers SDK could generate Stencil components from primitive definitions.

#### 5.3.3 Lit

- **What it is**: Google's minimal (~5KB) library for reactive Web Components using template literals.
- **Strengths**: Tiny bundle, excellent performance (30% less memory than Stencil), direct DOM updates, active community.
- **Weaknesses**: Same as Web Components — no agent-facing semantics.
- **PrimitiveLayers relationship**: Lit is the **recommended rendering engine** for PrimitiveLayers UI primitives due to its small footprint and framework-agnostic nature.

#### 5.3.4 shadcn/ui

- **What it is**: Copy-paste React component source code built on Radix UI headless primitives.
- **Strengths**: Full ownership of code, excellent composability within React, strong accessibility (ARIA).
- **Weaknesses**: React-only. No machine-readable schemas. No agent discovery. Composability is for human developers reading docs, not agents reading schemas.
- **PrimitiveLayers relationship**: PrimitiveLayers can provide an adapter for shadcn/ui primitives, wrapping them with schemas and discovery metadata.

#### 5.3.5 Vercel AI SDK

- **What it is**: TypeScript SDK for building AI-powered applications with tool-calling agents.
- **Strengths**: Type-safe tool definitions, streaming support, multi-model compatibility.
- **Weaknesses**: Tool-calling is function-level, not component/primitive-level. No UI composition. No discovery protocol beyond tool schemas.
- **PrimitiveLayers relationship**: Agent developers using Vercel AI SDK would use PrimitiveLayers' discovery protocol as a tool source. The two are complementary.

#### 5.3.6 Model Context Protocol (MCP)

- **What it is**: Open protocol by Anthropic for integrating AI apps with external tools, resources, and workflows.
- **Strengths**: Standardized client-host-server model, JSON-RPC transport, OAuth 2.1, tool/resource/prompt primitives.
- **Weaknesses**: MCP tools are stateless function calls, not composable UI primitives. No composition engine. No visual rendering. No composition constraints.
- **PrimitiveLayers relationship**: **MCP is the most important adjacent protocol.** PrimitiveLayers extends MCP's model into the UI and composition layer. A PrimitiveLayers server can expose primitives *as* MCP tools while adding composition semantics on top. The discovery protocol should be MCP-compatible where possible.

#### 5.3.7 Module Federation (Webpack 5 / Rspack)

- **What it is**: Runtime code sharing between independently deployed JavaScript applications.
- **Strengths**: Dynamic module loading, independent deployment, shared dependencies.
- **Weaknesses**: Infrastructure-level concern (bundler), not a composition or discovery framework. No schema, no agent-awareness.
- **PrimitiveLayers relationship**: Module Federation can be the *delivery mechanism* for primitive bundles — loading primitives from remote origins at runtime.

### 5.4 Competitive Moat

PrimitiveLayers' moat is the **protocol + ecosystem** combination:
1. **Protocol lock-in**: Once agents learn to speak the PrimitiveLayers discovery protocol, every app must implement it to be agent-configurable.
2. **Registry network effects**: More primitives in the registry → more agents integrate → more developers publish → flywheel.
3. **Composition intelligence**: The constraint solver and compatibility matrix become more valuable as the primitive ecosystem grows.
4. **First-mover in the gap**: No one occupies the intersection of "agent-aware" and "composable architecture" today.

---

## 6. Solution Architecture

### 6.1 System Overview

```
┌──────────────────────────────────────────────────────────────────┐
│                        PRIMITIVELAYERS                           │
│                                                                  │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────────────────┐│
│  │  Primitive   │  │   Agent      │  │    Composition           ││
│  │  Definition  │  │   Discovery  │  │    Engine                ││
│  │  SDK         │  │   Protocol   │  │                          ││
│  │             │  │              │  │  ┌────────────────────┐  ││
│  │  TypeScript  │  │  REST/JSON-  │  │  │ Constraint Solver  │  ││
│  │  Go          │  │  RPC         │  │  └────────────────────┘  ││
│  │             │  │              │  │  ┌────────────────────┐  ││
│  │  Schema DSL  │  │  MCP-compat  │  │  │ Layout Engine      │  ││
│  │  Validators  │  │  .well-known │  │  └────────────────────┘  ││
│  └──────┬──────┘  └──────┬───────┘  │  ┌────────────────────┐  ││
│         │                │          │  │ Data Pipe Resolver  │  ││
│         │                │          │  └────────────────────┘  ││
│         ▼                ▼          └────────────┬─────────────┘│
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                    Primitive Runtime                         ││
│  │                                                             ││
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐ ││
│  │  │ Sandbox  │  │ Renderer │  │ State    │  │ Event Bus  │ ││
│  │  │ Manager  │  │ (Lit/WC) │  │ Manager  │  │            │ ││
│  │  └──────────┘  └──────────┘  └──────────┘  └────────────┘ ││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                  │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────────────────┐│
│  │  CLI        │  │   Registry   │  │  Testing Framework       ││
│  │  Tool       │  │   (Hosted)   │  │                          ││
│  └─────────────┘  └──────────────┘  └──────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘
```

### 6.2 Component Architecture

#### 6.2.1 Primitive Definition SDK

**Purpose**: Let developers define primitives with schemas, constraints, and intents.

```
┌─────────────────────────────────────────┐
│          Primitive Definition SDK        │
│                                         │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ Schema       │  │ Constraint      │  │
│  │ Builder      │  │ Builder         │  │
│  │              │  │                 │  │
│  │ - inputs     │  │ - allowed_in    │  │
│  │ - outputs    │  │ - can_contain   │  │
│  │ - config     │  │ - requires      │  │
│  │ - events     │  │ - conflicts     │  │
│  └──────┬──────┘  └────────┬────────┘  │
│         │                   │          │
│         ▼                   ▼          │
│  ┌────────────────────────────────────┐│
│  │       Primitive Manifest (.json)   ││
│  │                                    ││
│  │  Machine-readable, versioned,      ││
│  │  publishable artifact              ││
│  └────────────────────────────────────┘│
└─────────────────────────────────────────┘
```

#### 6.2.2 Agent Discovery Protocol

**Purpose**: Standardized protocol for agents to discover, query, and compose primitives.

```
┌──────────┐                    ┌─────────────────────┐
│  Agent   │                    │  PrimitiveLayers     │
│  Client  │                    │  Application         │
│          │                    │                      │
│          │  1. GET /discover  │                      │
│          │ ──────────────────►│  Primitive Registry  │
│          │                    │  (in-app)            │
│          │  2. Manifest       │                      │
│          │ ◄──────────────────│                      │
│          │                    │                      │
│          │  3. GET /primitives│                      │
│          │     /{id}/schema   │                      │
│          │ ──────────────────►│  Schema Store        │
│          │                    │                      │
│          │  4. Full schema    │                      │
│          │ ◄──────────────────│                      │
│          │                    │                      │
│          │  5. POST /compose  │                      │
│          │     /validate      │                      │
│          │ ──────────────────►│  Composition Engine  │
│          │                    │                      │
│          │  6. Validation     │                      │
│          │     result         │                      │
│          │ ◄──────────────────│                      │
│          │                    │                      │
│          │  7. POST /compose  │                      │
│          │     /render        │                      │
│          │ ──────────────────►│  Renderer            │
│          │                    │                      │
│          │  8. Rendered       │                      │
│          │     composition    │                      │
│          │ ◄──────────────────│                      │
└──────────┘                    └─────────────────────┘
```

#### 6.2.3 Composition Engine

**Purpose**: Validate and execute primitive compositions.

```
┌─────────────────────────────────────────────────────┐
│                 Composition Engine                    │
│                                                      │
│  Input: CompositionTree (JSON)                       │
│                                                      │
│  ┌─────────────┐  ┌──────────────┐  ┌────────────┐ │
│  │  1. Parse    │  │  2. Resolve  │  │ 3. Check   │ │
│  │  Composition │─►│  Primitives  │─►│ Constraints│ │
│  │  Tree        │  │  (versions)  │  │            │ │
│  └─────────────┘  └──────────────┘  └─────┬──────┘ │
│                                            │        │
│                                            ▼        │
│  ┌─────────────┐  ┌──────────────┐  ┌────────────┐ │
│  │  6. Render   │  │  5. Resolve  │  │ 4. Validate│ │
│  │  Output      │◄─│  Data Pipes  │◄─│ Types      │ │
│  │              │  │              │  │            │ │
│  └─────────────┘  └──────────────┘  └────────────┘ │
│                                                      │
│  Output: RenderedComposition | ValidationErrors      │
└─────────────────────────────────────────────────────┘
```

### 6.3 Deployment Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     Production Deployment                        │
│                                                                  │
│  ┌────────────────┐    ┌───────────────────────────────────────┐│
│  │  Developer's   │    │  Hosted Registry (primitivelayers.dev)││
│  │  SaaS App      │    │                                       ││
│  │                │    │  ┌─────────┐  ┌─────────┐            ││
│  │  ┌──────────┐  │    │  │ Publish │  │ Search  │            ││
│  │  │ PL       │  │    │  │ API     │  │ API     │            ││
│  │  │ Runtime  │◄─┼────┼──│         │  │         │            ││
│  │  └──────────┘  │    │  └─────────┘  └─────────┘            ││
│  │                │    │  ┌─────────────────────┐              ││
│  │  ┌──────────┐  │    │  │ Primitive Store     │              ││
│  │  │ Discovery│  │    │  │ (schemas, manifests,│              ││
│  │  │ Endpoint │  │    │  │  versions)          │              ││
│  │  └──────────┘  │    │  └─────────────────────┘              ││
│  └───────┬────────┘    └───────────────────────────────────────┘│
│          │                                                       │
│          ▼                                                       │
│  ┌────────────────┐    ┌───────────────────────────────────────┐│
│  │  Agent Client  │    │  Enterprise Private Registry          ││
│  │  (LLM-powered) │    │  (self-hosted)                       ││
│  └────────────────┘    └───────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘
```

### 6.4 Data Flow

```
Developer              CLI             Registry           Agent
   │                    │                 │                  │
   │  define primitive  │                 │                  │
   │───────────────────►│                 │                  │
   │                    │                 │                  │
   │  validate          │                 │                  │
   │───────────────────►│                 │                  │
   │   ✓ valid          │                 │                  │
   │◄───────────────────│                 │                  │
   │                    │                 │                  │
   │  publish           │                 │                  │
   │───────────────────►│  upload         │                  │
   │                    │────────────────►│                  │
   │                    │  ✓ published    │                  │
   │                    │◄────────────────│                  │
   │                    │                 │                  │
   │                    │                 │  discover        │
   │                    │                 │◄─────────────────│
   │                    │                 │  manifest        │
   │                    │                 │─────────────────►│
   │                    │                 │                  │
   │                    │                 │  compose/validate│
   │                    │                 │◄─────────────────│
   │                    │                 │  result          │
   │                    │                 │─────────────────►│
```

---

## 7. Core Features & Requirements

### 7.1 P0 — Must Have (MVP)

#### F-001: Primitive Definition Schema

**Description**: A JSON Schema-based format for defining primitives with inputs, outputs, configuration, events, intents, and composition constraints.

**Acceptance Criteria**:
- [ ] Developer can define a primitive with `id`, `version`, `intent`, `inputs`, `outputs`, `config`, `events`, `constraints`
- [ ] Schema validates against the PrimitiveLayers meta-schema
- [ ] Schema supports TypeScript type inference (codegen)
- [ ] Schema supports nested object types, arrays, enums, unions
- [ ] Schema includes `description` fields for every property for agent comprehension
- [ ] Primitives declare a `kind` (UI, logic, layout, data-source)

#### F-002: Composition Constraint System

**Description**: Primitives declare which other primitives they can contain, be contained by, require, or conflict with.

**Acceptance Criteria**:
- [ ] Primitive can declare `can_contain: ["primitive-a", "primitive-b"]` (whitelist children)
- [ ] Primitive can declare `allowed_in: ["layout-*"]` (whitelist parents, supports globs)
- [ ] Primitive can declare `requires: ["auth-context"]` (dependency)
- [ ] Primitive can declare `conflicts_with: ["legacy-chart"]` (mutual exclusion)
- [ ] Primitive can declare `max_instances: 1` (singleton constraint)
- [ ] Constraints are evaluated transitively (if A requires B, and B requires C, then A requires C)
- [ ] Constraint violations produce human-readable error messages

#### F-003: Agent Discovery Endpoint

**Description**: A well-known HTTP endpoint that agents query to discover available primitives.

**Acceptance Criteria**:
- [ ] App exposes `GET /.well-known/primitivelayers/discover` returning a primitive manifest
- [ ] Manifest includes primitive IDs, versions, intents, and summary schemas
- [ ] Detailed schemas available at `GET /.well-known/primitivelayers/primitives/{id}`
- [ ] Composition constraints available at `GET /.well-known/primitivelayers/constraints`
- [ ] Endpoint supports content negotiation (JSON, JSON-RPC for MCP compat)
- [ ] Endpoint requires no authentication for public primitives (auth optional for private)

#### F-004: Composition Validation

**Description**: Server-side validation of proposed compositions before rendering.

**Acceptance Criteria**:
- [ ] Agent submits a composition tree (JSON) to `POST /.well-known/primitivelayers/compose/validate`
- [ ] Server validates: constraint satisfaction, type compatibility, data pipe validity
- [ ] Response includes `valid: true/false` with detailed error list
- [ ] Errors include `path` (where in the tree), `code`, `message`, `suggestion`
- [ ] Validation completes in < 50ms for compositions of up to 50 primitives

#### F-005: TypeScript SDK — Primitive Definition

**Description**: TypeScript SDK for defining primitives programmatically.

**Acceptance Criteria**:
- [ ] `@primitivelayers/sdk` npm package
- [ ] `definePrimitive()` function with full type inference
- [ ] `defineConstraints()` for composability rules
- [ ] `defineIntent()` for semantic intent declarations
- [ ] Generates JSON schema from TypeScript types
- [ ] Supports both class-based and functional primitive definition styles

#### F-006: CLI — Init, Define, Validate

**Description**: Command-line tool for scaffolding, defining, and validating primitives.

**Acceptance Criteria**:
- [ ] `pl init` scaffolds a new primitive project with boilerplate
- [ ] `pl define <name>` creates a new primitive definition file
- [ ] `pl validate` validates all primitives in the project against the meta-schema
- [ ] `pl validate --composition <file>` validates a composition against local primitives
- [ ] CLI outputs clear, actionable error messages
- [ ] CLI supports `--json` output for CI/CD integration

### 7.2 P1 — Should Have (Beta)

#### F-007: Composition Rendering

**Description**: Server-side rendering of validated compositions into deliverable output.

**Acceptance Criteria**:
- [ ] `POST /.well-known/primitivelayers/compose/render` accepts a validated composition
- [ ] Returns rendered output in requested format (HTML, JSON component tree, Web Component bundle)
- [ ] Supports streaming rendering for large compositions
- [ ] Rendered output includes necessary CSS and JavaScript
- [ ] Rendering is sandboxed (primitives cannot access each other's state directly)

#### F-008: Data Pipe System

**Description**: Typed data connections between primitives in a composition.

**Acceptance Criteria**:
- [ ] Primitives declare `output_ports` and `input_ports` with typed schemas
- [ ] Compositions declare `data_pipes` connecting output ports to input ports
- [ ] Type compatibility is checked during validation (structural typing)
- [ ] Data pipes support transformations (map, filter, select fields)
- [ ] Data pipes are reactive — changes propagate automatically

#### F-009: Primitive Versioning

**Description**: Semantic versioning with automated compatibility checking.

**Acceptance Criteria**:
- [ ] Primitives use semver (`major.minor.patch`)
- [ ] `pl version bump [major|minor|patch]` updates version
- [ ] Breaking change detection: compares current schema to previous version
- [ ] Additions to optional config = minor. Removals or type changes = major.
- [ ] Compatibility matrix generated for all published versions
- [ ] Compositions pin versions with range support (`^1.0.0`, `~1.2.0`, `>=1.0.0 <2.0.0`)

#### F-010: Registry — Publish and Discover

**Description**: Hosted registry for publishing and discovering primitive sets.

**Acceptance Criteria**:
- [ ] `pl publish` uploads primitive set to registry
- [ ] Registry assigns unique namespace (`@org/primitive-name`)
- [ ] Registry provides search API (by intent, name, tags)
- [ ] Registry serves primitive schemas for agent discovery
- [ ] Registry tracks download counts and usage analytics
- [ ] Registry enforces semver and prevents overwriting published versions

#### F-011: Go SDK — Primitive Definition

**Description**: Go SDK for defining primitives in server-side environments.

**Acceptance Criteria**:
- [ ] `github.com/primitivelayers/sdk-go` module
- [ ] `DefinePrimitive()` function with struct-tag-based schema generation
- [ ] Schema generation via struct tags and reflection
- [ ] Constraint definition via builder pattern
- [ ] Server integration (Chi/Echo middleware)
- [ ] gRPC and REST interop

#### F-012: Agent Composition Testing

**Description**: Framework for testing how agents will compose primitives.

**Acceptance Criteria**:
- [ ] `pl test` runs composition test suites
- [ ] Tests define input compositions and expected validation outcomes
- [ ] Tests can simulate agent discovery and composition workflows
- [ ] Tests generate coverage reports (which primitives were composed, which constraints were hit)
- [ ] Tests support snapshot testing for rendered compositions

### 7.3 P2 — Nice to Have (GA)

#### F-013: Enterprise Governance

**Description**: Policy engine for controlling agent compositions in enterprise environments.

**Acceptance Criteria**:
- [ ] Admin console for defining composition policies
- [ ] Policies support role-based access (RBAC) for primitives
- [ ] Policies support security tier restrictions
- [ ] All compositions logged in audit trail
- [ ] SSO integration (SAML, OIDC)

#### F-014: Private Registry

**Description**: Self-hosted primitive registry for enterprises.

**Acceptance Criteria**:
- [ ] Docker/Helm chart for self-hosted deployment
- [ ] Syncs with hosted registry for public primitives
- [ ] Internal primitives never leave the enterprise network
- [ ] Supports air-gapped environments

#### F-015: Compatibility Matrix Generator

**Description**: Visual tool showing which primitives can compose with which.

**Acceptance Criteria**:
- [ ] `pl compat-matrix` generates interactive HTML report
- [ ] Matrix shows green (composable), red (conflicting), yellow (conditional)
- [ ] Drill-down shows specific constraint details
- [ ] Export to JSON for CI/CD integration

#### F-016: Real-time Composition Updates

**Description**: WebSocket-based live updates when primitives change.

**Acceptance Criteria**:
- [ ] Agents subscribe to primitive update events
- [ ] When a primitive is updated, connected agents receive notification
- [ ] Notification includes diff (what changed) and compatibility impact
- [ ] Agents can auto-migrate compositions if changes are non-breaking

---

## 8. Primitive Definition Specification

### 8.1 Meta-Schema Overview

Every primitive is defined by a **Primitive Definition Document** (PDD) conforming to the PrimitiveLayers meta-schema. The PDD is a JSON document (or TypeScript/Go code that generates JSON) containing all information an agent needs to understand, configure, and compose the primitive.

### 8.2 Complete Primitive Definition Schema

```json
{
  "$schema": "https://primitivelayers.dev/schemas/v1/primitive.json",
  "$id": "https://primitivelayers.dev/schemas/v1/primitive.json",
  "type": "object",
  "required": ["id", "version", "kind", "intent", "schema"],
  "properties": {
    "id": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9-]*$",
      "description": "Unique identifier for the primitive. Lowercase, alphanumeric, hyphens.",
      "examples": ["metric-card", "timeseries-chart", "layout-grid"]
    },
    "version": {
      "type": "string",
      "pattern": "^\\d+\\.\\d+\\.\\d+(-[a-zA-Z0-9.]+)?$",
      "description": "Semantic version string.",
      "examples": ["1.0.0", "2.1.0-beta.1"]
    },
    "kind": {
      "type": "string",
      "enum": ["ui", "logic", "layout", "data-source", "transformer", "composite"],
      "description": "The category of primitive."
    },
    "intent": {
      "$ref": "#/$defs/IntentDeclaration"
    },
    "schema": {
      "$ref": "#/$defs/PrimitiveSchema"
    },
    "constraints": {
      "$ref": "#/$defs/CompositionConstraints"
    },
    "lifecycle": {
      "$ref": "#/$defs/LifecycleHooks"
    },
    "metadata": {
      "$ref": "#/$defs/PrimitiveMetadata"
    }
  },
  "$defs": {
    "IntentDeclaration": {
      "type": "object",
      "required": ["primary"],
      "properties": {
        "primary": {
          "type": "string",
          "description": "Machine-readable primary intent identifier.",
          "examples": ["display-single-metric", "extract-tasks-from-data"]
        },
        "description": {
          "type": "string",
          "description": "Human and agent readable description of what the primitive does.",
          "maxLength": 500
        },
        "categories": {
          "type": "array",
          "items": { "type": "string" },
          "description": "Semantic categories for discovery.",
          "examples": [["visualization", "metrics"], ["data-processing", "extraction"]]
        },
        "capabilities": {
          "type": "array",
          "items": { "type": "string" },
          "description": "Specific capabilities this primitive provides.",
          "examples": [["render-chart", "filter-by-time-range", "export-png"]]
        },
        "examples": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "description": { "type": "string" },
              "config": { "type": "object" }
            }
          },
          "description": "Example configurations for agent comprehension."
        }
      }
    },
    "PrimitiveSchema": {
      "type": "object",
      "properties": {
        "config": {
          "type": "object",
          "description": "JSON Schema defining the primitive's configuration inputs.",
          "additionalProperties": true
        },
        "input_ports": {
          "type": "array",
          "items": { "$ref": "#/$defs/Port" },
          "description": "Named typed inputs that receive data from other primitives."
        },
        "output_ports": {
          "type": "array",
          "items": { "$ref": "#/$defs/Port" },
          "description": "Named typed outputs that provide data to other primitives."
        },
        "events": {
          "type": "array",
          "items": { "$ref": "#/$defs/EventDeclaration" },
          "description": "Events this primitive can emit."
        },
        "slots": {
          "type": "array",
          "items": { "$ref": "#/$defs/SlotDeclaration" },
          "description": "Named slots where child primitives can be placed."
        },
        "state": {
          "type": "object",
          "description": "Internal state schema (not directly configurable by agents).",
          "additionalProperties": true
        }
      }
    },
    "Port": {
      "type": "object",
      "required": ["name", "type_schema"],
      "properties": {
        "name": {
          "type": "string",
          "description": "Port identifier."
        },
        "type_schema": {
          "type": "object",
          "description": "JSON Schema defining the port's data type."
        },
        "required": {
          "type": "boolean",
          "default": false
        },
        "description": {
          "type": "string"
        }
      }
    },
    "EventDeclaration": {
      "type": "object",
      "required": ["name"],
      "properties": {
        "name": { "type": "string" },
        "payload_schema": { "type": "object" },
        "description": { "type": "string" }
      }
    },
    "SlotDeclaration": {
      "type": "object",
      "required": ["name"],
      "properties": {
        "name": {
          "type": "string",
          "description": "Slot identifier."
        },
        "description": { "type": "string" },
        "allowed_kinds": {
          "type": "array",
          "items": { "type": "string" },
          "description": "Which primitive kinds can be placed in this slot."
        },
        "max_children": {
          "type": "integer",
          "minimum": 1
        },
        "required": {
          "type": "boolean",
          "default": false
        }
      }
    },
    "CompositionConstraints": {
      "type": "object",
      "properties": {
        "can_contain": {
          "type": "array",
          "items": { "type": "string" },
          "description": "Primitive IDs or glob patterns this primitive can contain as children."
        },
        "allowed_in": {
          "type": "array",
          "items": { "type": "string" },
          "description": "Primitive IDs or glob patterns this primitive can be placed inside."
        },
        "requires": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "primitive_id": { "type": "string" },
              "relationship": {
                "type": "string",
                "enum": ["ancestor", "sibling", "anywhere"]
              }
            }
          },
          "description": "Other primitives that must be present in the composition."
        },
        "conflicts_with": {
          "type": "array",
          "items": { "type": "string" },
          "description": "Primitive IDs that cannot coexist in the same composition."
        },
        "max_instances": {
          "type": "integer",
          "minimum": 1,
          "description": "Maximum number of instances of this primitive in a single composition."
        },
        "min_children": {
          "type": "integer",
          "minimum": 0,
          "description": "Minimum number of children required."
        },
        "max_children": {
          "type": "integer",
          "minimum": 0,
          "description": "Maximum number of children allowed."
        }
      }
    },
    "LifecycleHooks": {
      "type": "object",
      "properties": {
        "on_compose": {
          "type": "string",
          "description": "Hook called when this primitive is added to a composition."
        },
        "on_decompose": {
          "type": "string",
          "description": "Hook called when this primitive is removed from a composition."
        },
        "on_config_change": {
          "type": "string",
          "description": "Hook called when configuration changes."
        },
        "on_data_receive": {
          "type": "string",
          "description": "Hook called when data arrives on an input port."
        }
      }
    },
    "PrimitiveMetadata": {
      "type": "object",
      "properties": {
        "display_name": { "type": "string" },
        "icon": { "type": "string" },
        "tags": { "type": "array", "items": { "type": "string" } },
        "author": { "type": "string" },
        "license": { "type": "string" },
        "repository": { "type": "string", "format": "uri" },
        "documentation": { "type": "string", "format": "uri" },
        "deprecated": { "type": "boolean", "default": false },
        "superseded_by": { "type": "string" },
        "min_runtime_version": { "type": "string" }
      }
    }
  }
}
```

### 8.3 Example: MetricCard Primitive Definition

```json
{
  "id": "metric-card",
  "version": "1.2.0",
  "kind": "ui",
  "intent": {
    "primary": "display-single-metric",
    "description": "Displays a single numeric metric with optional trend indicator, sparkline, and comparison value. Useful for KPI dashboards.",
    "categories": ["visualization", "metrics", "dashboard"],
    "capabilities": ["render-metric", "show-trend", "show-sparkline"],
    "examples": [
      {
        "description": "Show monthly revenue with trend",
        "config": {
          "metric": "monthly_revenue",
          "label": "Monthly Revenue",
          "format": "currency",
          "show_trend": true,
          "trend_period": "month"
        }
      },
      {
        "description": "Show active users count",
        "config": {
          "metric": "active_users",
          "label": "Active Users",
          "format": "number",
          "show_sparkline": true
        }
      }
    ]
  },
  "schema": {
    "config": {
      "type": "object",
      "required": ["metric"],
      "properties": {
        "metric": {
          "type": "string",
          "description": "The metric identifier to display. Must reference a valid metric in the data source."
        },
        "label": {
          "type": "string",
          "description": "Display label for the metric. Defaults to metric name if not provided."
        },
        "format": {
          "type": "string",
          "enum": ["number", "currency", "percentage", "duration", "bytes"],
          "default": "number",
          "description": "How to format the metric value."
        },
        "show_trend": {
          "type": "boolean",
          "default": false,
          "description": "Whether to show a trend arrow indicator."
        },
        "trend_period": {
          "type": "string",
          "enum": ["hour", "day", "week", "month"],
          "default": "day",
          "description": "The comparison period for trend calculation."
        },
        "show_sparkline": {
          "type": "boolean",
          "default": false,
          "description": "Whether to show a sparkline chart of recent values."
        },
        "threshold": {
          "type": "object",
          "properties": {
            "warning": { "type": "number" },
            "critical": { "type": "number" },
            "direction": {
              "type": "string",
              "enum": ["above", "below"],
              "default": "above"
            }
          },
          "description": "Threshold values for color-coding the metric."
        },
        "size": {
          "type": "string",
          "enum": ["small", "medium", "large"],
          "default": "medium"
        }
      }
    },
    "input_ports": [
      {
        "name": "data",
        "type_schema": {
          "type": "object",
          "properties": {
            "value": { "type": "number" },
            "previous_value": { "type": "number" },
            "history": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "timestamp": { "type": "string", "format": "date-time" },
                  "value": { "type": "number" }
                }
              }
            }
          }
        },
        "required": false,
        "description": "External data input. If not connected, the primitive fetches data from its configured metric source."
      }
    ],
    "output_ports": [
      {
        "name": "selected_metric",
        "type_schema": {
          "type": "object",
          "properties": {
            "metric_id": { "type": "string" },
            "current_value": { "type": "number" }
          }
        },
        "description": "Emitted when the user clicks on the metric card."
      }
    ],
    "events": [
      {
        "name": "metric-click",
        "payload_schema": {
          "type": "object",
          "properties": {
            "metric_id": { "type": "string" },
            "value": { "type": "number" }
          }
        },
        "description": "Fired when the metric card is clicked."
      },
      {
        "name": "threshold-breached",
        "payload_schema": {
          "type": "object",
          "properties": {
            "metric_id": { "type": "string" },
            "level": { "type": "string", "enum": ["warning", "critical"] },
            "value": { "type": "number" }
          }
        },
        "description": "Fired when the metric value crosses a threshold."
      }
    ],
    "slots": []
  },
  "constraints": {
    "allowed_in": ["layout-*", "dashboard-*"],
    "max_instances": 20,
    "requires": [
      {
        "primitive_id": "data-source",
        "relationship": "ancestor"
      }
    ]
  },
  "metadata": {
    "display_name": "Metric Card",
    "icon": "chart-bar",
    "tags": ["dashboard", "metrics", "kpi", "visualization"],
    "author": "PrimitiveLayers Core",
    "license": "MIT"
  }
}
```

### 8.4 Versioning Rules

| Change Type | Version Bump | Examples |
|---|---|---|
| Add optional config property | Minor | Adding `show_sparkline: boolean` with default |
| Add new event | Minor | Adding `threshold-breached` event |
| Add new output port | Minor | Adding `selected_metric` output |
| Change config property type | **Major** | `metric: string` → `metric: object` |
| Remove config property | **Major** | Removing `format` property |
| Make optional property required | **Major** | `label?: string` → `label: string` |
| Change constraint (breaking) | **Major** | Removing `layout-grid` from `allowed_in` |
| Add constraint (non-breaking) | Minor | Adding `dashboard-panel` to `allowed_in` |
| Fix bug in rendering | Patch | Fix sparkline rendering glitch |
| Update description/metadata | Patch | Improve intent description |

### 8.5 Primitive Kind Definitions

| Kind | Description | Has UI | Has Slots | Has Data Ports | Example |
|---|---|---|---|---|---|
| `ui` | Visual component that renders to DOM | ✓ | Optional | Optional | MetricCard, Chart |
| `logic` | Business logic with no visual output | ✗ | ✗ | ✓ | TaskExtractor, Filter |
| `layout` | Arranges child primitives spatially | ✓ | ✓ (required) | ✗ | Grid, Stack, Tabs |
| `data-source` | Provides data to descendant primitives | ✗ | ✓ | ✓ (output) | APISource, WebSocket |
| `transformer` | Transforms data between ports | ✗ | ✗ | ✓ (in+out) | MapTransform, Filter |
| `composite` | Pre-composed group of primitives | ✓ | ✓ | ✓ | CompleteDashboard |

---

## 9. Agent Discovery Protocol

### 9.1 Protocol Overview

The Agent Discovery Protocol (ADP) is a REST/JSON-based protocol that enables agent clients to discover, query, and compose primitives in any PrimitiveLayers-enabled application. The protocol is designed to be:

1. **Self-describing**: Agents can start from a single well-known URL and discover everything.
2. **MCP-compatible**: Can be served alongside MCP endpoints; primitives can be exposed as MCP tools.
3. **Cacheable**: Manifests and schemas include ETags and cache headers.
4. **Incrementally navigable**: Agents fetch only what they need (manifest → specific schemas → constraints).

### 9.2 Well-Known Entry Point

All PrimitiveLayers-enabled applications MUST expose:

```
GET /.well-known/primitivelayers/discover
```

### 9.3 Protocol Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/.well-known/primitivelayers/discover` | Root discovery — returns app manifest |
| `GET` | `/.well-known/primitivelayers/primitives` | List all primitives (paginated) |
| `GET` | `/.well-known/primitivelayers/primitives/{id}` | Get full primitive definition |
| `GET` | `/.well-known/primitivelayers/primitives/{id}/schema` | Get primitive schema only |
| `GET` | `/.well-known/primitivelayers/constraints` | Get all composition constraints |
| `GET` | `/.well-known/primitivelayers/constraints/{id}` | Get constraints for a specific primitive |
| `POST` | `/.well-known/primitivelayers/compose/validate` | Validate a composition tree |
| `POST` | `/.well-known/primitivelayers/compose/render` | Render a validated composition |
| `GET` | `/.well-known/primitivelayers/compose/{composition_id}` | Retrieve a saved composition |
| `POST` | `/.well-known/primitivelayers/compose/save` | Save a composition for later use |
| `WS` | `/.well-known/primitivelayers/events` | WebSocket for real-time updates |

### 9.4 Wire Format

#### 9.4.1 Discovery Response

```http
GET /.well-known/primitivelayers/discover HTTP/1.1
Host: app.example.com
Accept: application/json

HTTP/1.1 200 OK
Content-Type: application/json
ETag: "abc123"
Cache-Control: max-age=300

{
  "protocol_version": "1.0.0",
  "app": {
    "name": "ExampleDashboard",
    "version": "3.2.1",
    "description": "A composable dashboard application",
    "publisher": "@example-corp",
    "documentation_url": "https://docs.example.com/primitives"
  },
  "runtime": {
    "version": "1.0.0",
    "render_targets": ["html", "json-tree", "web-component"],
    "max_composition_depth": 10,
    "max_primitives_per_composition": 100
  },
  "primitives": {
    "count": 12,
    "list_url": "/.well-known/primitivelayers/primitives",
    "summary": [
      {
        "id": "metric-card",
        "version": "1.2.0",
        "kind": "ui",
        "intent": "display-single-metric",
        "description": "Displays a single numeric metric with trend"
      },
      {
        "id": "timeseries-chart",
        "version": "2.0.0",
        "kind": "ui",
        "intent": "display-time-series-data",
        "description": "Interactive time series chart with zoom and pan"
      },
      {
        "id": "layout-grid",
        "version": "1.0.0",
        "kind": "layout",
        "intent": "arrange-children-in-grid",
        "description": "Arranges child primitives in a responsive grid"
      }
    ]
  },
  "constraints_url": "/.well-known/primitivelayers/constraints",
  "compose_url": "/.well-known/primitivelayers/compose",
  "authentication": {
    "required": false,
    "methods": ["bearer", "api-key"],
    "scopes": ["compose:read", "compose:write", "compose:render"]
  },
  "links": {
    "mcp_endpoint": "/.well-known/mcp",
    "openapi_spec": "/api/openapi.json"
  }
}
```

#### 9.4.2 Primitive Detail Response

```http
GET /.well-known/primitivelayers/primitives/metric-card HTTP/1.1
Host: app.example.com
Accept: application/json

HTTP/1.1 200 OK
Content-Type: application/json
ETag: "def456"

{
  "id": "metric-card",
  "version": "1.2.0",
  "kind": "ui",
  "intent": { ... },
  "schema": { ... },
  "constraints": { ... },
  "metadata": { ... },
  "_links": {
    "self": "/.well-known/primitivelayers/primitives/metric-card",
    "schema": "/.well-known/primitivelayers/primitives/metric-card/schema",
    "constraints": "/.well-known/primitivelayers/constraints/metric-card",
    "versions": "/.well-known/primitivelayers/primitives/metric-card/versions",
    "examples": "/.well-known/primitivelayers/primitives/metric-card/examples"
  }
}
```

#### 9.4.3 Composition Validation Request/Response

```http
POST /.well-known/primitivelayers/compose/validate HTTP/1.1
Host: app.example.com
Content-Type: application/json

{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "version": "^1.0.0",
      "config": {
        "columns": 2,
        "gap": "16px"
      },
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "version": "^1.0.0",
          "config": {
            "metric": "monthly_revenue",
            "format": "currency",
            "show_trend": true
          }
        },
        {
          "slot": "default",
          "primitive": "metric-card",
          "version": "^1.0.0",
          "config": {
            "metric": "active_users",
            "format": "number"
          }
        },
        {
          "slot": "default",
          "primitive": "timeseries-chart",
          "version": "^2.0.0",
          "config": {
            "metrics": ["daily_signups"],
            "range": "30d"
          }
        }
      ]
    },
    "data_pipes": []
  },
  "options": {
    "strict": true,
    "check_data_types": true,
    "resolve_versions": true
  }
}
```

**Success Response:**

```json
{
  "valid": true,
  "resolved_versions": {
    "layout-grid": "1.0.0",
    "metric-card": "1.2.0",
    "timeseries-chart": "2.0.0"
  },
  "warnings": [],
  "composition_id": "comp_abc123",
  "render_url": "/.well-known/primitivelayers/compose/render"
}
```

**Failure Response:**

```json
{
  "valid": false,
  "errors": [
    {
      "code": "CONSTRAINT_VIOLATION",
      "path": "$.root.children[2]",
      "message": "timeseries-chart requires a 'data-source' primitive as an ancestor",
      "primitive": "timeseries-chart",
      "constraint": "requires",
      "suggestion": "Wrap the composition in a 'data-source' primitive or connect a data pipe to the 'data' input port"
    }
  ],
  "warnings": [
    {
      "code": "DEPRECATED_PRIMITIVE",
      "path": "$.root.children[0]",
      "message": "metric-card v1.2.0 is deprecated. Consider upgrading to v2.0.0",
      "severity": "info"
    }
  ]
}
```

### 9.5 MCP Compatibility Layer

PrimitiveLayers servers can optionally expose primitives as MCP tools:

```json
{
  "jsonrpc": "2.0",
  "method": "tools/list",
  "id": 1
}

{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "tools": [
      {
        "name": "pl_discover",
        "description": "Discover available PrimitiveLayers primitives",
        "inputSchema": {
          "type": "object",
          "properties": {
            "filter_kind": {
              "type": "string",
              "enum": ["ui", "logic", "layout", "data-source"]
            },
            "filter_intent": {
              "type": "string"
            }
          }
        }
      },
      {
        "name": "pl_compose",
        "description": "Compose primitives into an interface",
        "inputSchema": {
          "type": "object",
          "required": ["composition"],
          "properties": {
            "composition": {
              "type": "object",
              "description": "Composition tree following PrimitiveLayers schema"
            },
            "validate_only": {
              "type": "boolean",
              "default": false
            }
          }
        }
      }
    ]
  }
}
```

### 9.6 Authentication & Authorization

| Scope | Permits |
|---|---|
| `compose:read` | Discover primitives and read schemas |
| `compose:write` | Submit compositions for validation |
| `compose:render` | Render compositions to output |
| `compose:save` | Save compositions for later retrieval |
| `admin:policy` | Manage composition policies |
| `admin:audit` | Read audit logs |

Authentication is optional for public primitives. When required, the protocol supports:
- **Bearer tokens** (OAuth 2.1 / JWT)
- **API keys** (for server-to-server)
- **MCP OAuth flow** (when served via MCP)

---

## 10. Composition Engine

### 10.1 Overview

The Composition Engine is the server-side component that validates, resolves, and renders primitive compositions. It is the "brain" of PrimitiveLayers — the component that ensures compositions are valid, type-safe, and renderable.

### 10.2 Composition Tree Structure

A composition is represented as a tree of primitive instances:

```typescript
interface CompositionTree {
  root: PrimitiveInstance;
  data_pipes: DataPipe[];
  metadata?: CompositionMetadata;
}

interface PrimitiveInstance {
  primitive: string;        // primitive ID
  version: string;          // semver range
  config: Record<string, unknown>;
  children?: ChildAssignment[];
  instance_id?: string;     // auto-generated if not provided
}

interface ChildAssignment {
  slot: string;             // which slot to place the child in
  primitive: string;
  version: string;
  config: Record<string, unknown>;
  children?: ChildAssignment[];
  instance_id?: string;
}

interface DataPipe {
  from: { instance_id: string; port: string };
  to: { instance_id: string; port: string };
  transform?: PipeTransform;
}

interface PipeTransform {
  type: "map" | "filter" | "select" | "custom";
  expression: string;       // JSONPath or simple expression
}

interface CompositionMetadata {
  name?: string;
  description?: string;
  created_by?: string;
  tags?: string[];
}
```

### 10.3 Validation Pipeline

The composition engine processes compositions through a multi-stage validation pipeline:

```
Input: CompositionTree
  │
  ▼
┌──────────────────────────┐
│ Stage 1: Parse & Resolve │  - Parse JSON structure
│                          │  - Resolve version ranges to specific versions
│                          │  - Verify all primitive IDs exist
└────────────┬─────────────┘
             │
             ▼
┌──────────────────────────┐
│ Stage 2: Schema Validate │  - Validate each primitive's config against its schema
│                          │  - Check required fields, types, enums
│                          │  - Apply default values
└────────────┬─────────────┘
             │
             ▼
┌──────────────────────────┐
│ Stage 3: Constraint Check│  - Check can_contain / allowed_in constraints
│                          │  - Check requires / conflicts_with
│                          │  - Check max_instances, min/max_children
│                          │  - Transitive dependency resolution
└────────────┬─────────────┘
             │
             ▼
┌──────────────────────────┐
│ Stage 4: Slot Validation │  - Verify children are assigned to valid slots
│                          │  - Check slot kind restrictions
│                          │  - Check slot capacity limits
└────────────┬─────────────┘
             │
             ▼
┌──────────────────────────┐
│ Stage 5: Data Pipe Check │  - Verify port existence on both ends
│                          │  - Type-check: output type compatible with input type
│                          │  - Detect cycles in data flow graph
│                          │  - Validate transform expressions
└────────────┬─────────────┘
             │
             ▼
┌──────────────────────────┐
│ Stage 6: Policy Check    │  - Apply enterprise composition policies
│                          │  - RBAC checks
│                          │  - Security tier validation
└────────────┬─────────────┘
             │
             ▼
Output: ValidationResult {
  valid: boolean;
  errors: ValidationError[];
  warnings: ValidationWarning[];
  resolved_tree: ResolvedCompositionTree;
}
```

### 10.4 Constraint Solver Algorithm

The constraint solver uses a two-phase approach:

**Phase 1: Local constraint evaluation**
```
for each node N in composition tree (breadth-first):
  P = primitive_definition(N.primitive)
  parent = parent_node(N)

  // Parent-child constraint check
  if parent:
    if P.constraints.allowed_in is defined:
      assert parent.primitive matches any pattern in P.constraints.allowed_in
    parent_def = primitive_definition(parent.primitive)
    if parent_def.constraints.can_contain is defined:
      assert N.primitive matches any pattern in parent_def.constraints.can_contain

  // Slot validation
  if N is child:
    slot_def = parent_def.schema.slots.find(s => s.name == N.slot)
    assert slot_def exists
    if slot_def.allowed_kinds:
      assert P.kind in slot_def.allowed_kinds

  // Instance count check
  count = count_instances(tree, N.primitive)
  if P.constraints.max_instances:
    assert count <= P.constraints.max_instances
```

**Phase 2: Global constraint evaluation**
```
// Dependency resolution
for each node N in composition tree:
  P = primitive_definition(N.primitive)
  for each requirement R in P.constraints.requires:
    if R.relationship == "ancestor":
      assert any_ancestor(N, R.primitive_id)
    elif R.relationship == "sibling":
      assert any_sibling(N, R.primitive_id)
    elif R.relationship == "anywhere":
      assert exists_in_tree(tree, R.primitive_id)

// Conflict detection
for each pair (A, B) in all_nodes(tree):
  P_A = primitive_definition(A.primitive)
  P_B = primitive_definition(B.primitive)
  assert A.primitive not in P_B.constraints.conflicts_with
  assert B.primitive not in P_A.constraints.conflicts_with
```

### 10.5 Type Compatibility Checker

Data pipe type checking uses **structural subtyping** (similar to TypeScript):

```typescript
function isTypeCompatible(
  outputSchema: JSONSchema,
  inputSchema: JSONSchema
): boolean {
  // An output type is compatible with an input type if
  // every required property in the input schema exists in
  // the output schema with a compatible type.

  if (inputSchema.type !== outputSchema.type) {
    // Exception: number is compatible with integer
    if (inputSchema.type === 'number' && outputSchema.type === 'integer') {
      return true;
    }
    return false;
  }

  if (inputSchema.type === 'object') {
    const requiredProps = inputSchema.required || [];
    for (const prop of requiredProps) {
      if (!outputSchema.properties?.[prop]) {
        return false; // Missing required property
      }
      if (!isTypeCompatible(
        outputSchema.properties[prop],
        inputSchema.properties[prop]
      )) {
        return false; // Incompatible property type
      }
    }
    return true;
  }

  if (inputSchema.type === 'array') {
    return isTypeCompatible(
      outputSchema.items,
      inputSchema.items
    );
  }

  // Primitive types: exact match (already checked above)
  return true;
}
```

### 10.6 Rendering Pipeline

Once a composition is validated, it flows through the rendering pipeline:

```
ValidatedComposition
        │
        ▼
┌───────────────────┐
│ 1. Instantiate    │  Create primitive instances with resolved configs
│    Primitives     │  Assign instance IDs
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│ 2. Wire Data      │  Connect data pipes between instances
│    Pipes          │  Set up reactive subscriptions
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│ 3. Layout         │  Run layout engine to determine spatial arrangement
│    Calculation    │  Apply CSS grid/flex based on layout primitives
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│ 4. Render         │  Render each primitive to its output format
│    Primitives     │  (HTML, Web Component, JSON tree)
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│ 5. Sandbox &      │  Wrap each primitive in sandbox boundary
│    Assemble       │  Assemble into final output
└────────┬──────────┘
         │
         ▼
    RenderedOutput
    (HTML / JSON / WC bundle)
```

---

## 11. SDK Design

### 11.1 TypeScript SDK

#### 11.1.1 Package Structure

```
@primitivelayers/sdk
├── core/           # Core types and interfaces
├── define/         # Primitive definition API
├── compose/        # Composition building API
├── validate/       # Client-side validation
├── runtime/        # Browser runtime
├── server/         # Server-side runtime (Node.js/Deno)
└── testing/        # Test utilities
```

#### 11.1.2 Core API — Defining Primitives

```typescript
import {
  definePrimitive,
  defineLayout,
  defineLogic,
  Schema,
  Port,
  Constraint,
  Intent,
} from '@primitivelayers/sdk';

// ─── UI Primitive Example ───────────────────────────────────────

const MetricCard = definePrimitive({
  id: 'metric-card',
  version: '1.2.0',
  kind: 'ui',

  intent: Intent.create({
    primary: 'display-single-metric',
    description: 'Displays a single numeric metric with optional trend indicator',
    categories: ['visualization', 'metrics', 'dashboard'],
    capabilities: ['render-metric', 'show-trend', 'show-sparkline'],
  }),

  schema: {
    config: Schema.object({
      metric: Schema.string().required().describe('The metric identifier to display'),
      label: Schema.string().optional().describe('Display label for the metric'),
      format: Schema.enum(['number', 'currency', 'percentage', 'duration', 'bytes'])
        .default('number')
        .describe('How to format the metric value'),
      show_trend: Schema.boolean().default(false),
      trend_period: Schema.enum(['hour', 'day', 'week', 'month']).default('day'),
      show_sparkline: Schema.boolean().default(false),
      threshold: Schema.object({
        warning: Schema.number().optional(),
        critical: Schema.number().optional(),
        direction: Schema.enum(['above', 'below']).default('above'),
      }).optional(),
      size: Schema.enum(['small', 'medium', 'large']).default('medium'),
    }),

    inputPorts: [
      Port.input('data', Schema.object({
        value: Schema.number(),
        previous_value: Schema.number().optional(),
        history: Schema.array(Schema.object({
          timestamp: Schema.dateTime(),
          value: Schema.number(),
        })).optional(),
      })).optional().describe('External data input'),
    ],

    outputPorts: [
      Port.output('selected_metric', Schema.object({
        metric_id: Schema.string(),
        current_value: Schema.number(),
      })).describe('Emitted when the metric card is clicked'),
    ],

    events: [
      { name: 'metric-click', payload: Schema.object({
        metric_id: Schema.string(),
        value: Schema.number(),
      })},
      { name: 'threshold-breached', payload: Schema.object({
        metric_id: Schema.string(),
        level: Schema.enum(['warning', 'critical']),
        value: Schema.number(),
      })},
    ],
  },

  constraints: Constraint.builder()
    .allowedIn('layout-*', 'dashboard-*')
    .maxInstances(20)
    .requires('data-source', { relationship: 'ancestor' })
    .build(),

  // Rendering implementation
  render: (config, ports, context) => {
    // Return Lit template, JSX, or HTML string
    return context.html`
      <pl-metric-card
        .metric=${config.metric}
        .label=${config.label}
        .format=${config.format}
        .showTrend=${config.show_trend}
        .value=${ports.data?.value}
      ></pl-metric-card>
    `;
  },
});

export default MetricCard;
```

#### 11.1.3 Layout Primitive Example

```typescript
import { defineLayout, Schema, Constraint, Slot } from '@primitivelayers/sdk';

const LayoutGrid = defineLayout({
  id: 'layout-grid',
  version: '1.0.0',

  intent: Intent.create({
    primary: 'arrange-children-in-grid',
    description: 'Arranges child primitives in a responsive CSS grid layout',
    categories: ['layout', 'grid', 'responsive'],
  }),

  schema: {
    config: Schema.object({
      columns: Schema.integer().min(1).max(12).default(2)
        .describe('Number of grid columns'),
      gap: Schema.string().default('16px')
        .describe('Gap between grid items (CSS value)'),
      min_child_width: Schema.string().default('200px')
        .describe('Minimum width per child before wrapping'),
      padding: Schema.string().default('0')
        .describe('Padding around the grid'),
    }),

    slots: [
      Slot.define('default', {
        description: 'Grid items — any UI, layout, or composite primitive',
        allowedKinds: ['ui', 'layout', 'composite'],
        maxChildren: 50,
      }),
    ],
  },

  constraints: Constraint.builder()
    .canContain('*')             // Can contain any primitive
    .allowedIn('layout-*', 'root')
    .minChildren(1)
    .maxChildren(50)
    .build(),

  render: (config, slots, context) => {
    return context.html`
      <div style="
        display: grid;
        grid-template-columns: repeat(${config.columns}, 1fr);
        gap: ${config.gap};
        padding: ${config.padding};
      ">
        ${slots.default.map(child => context.renderChild(child))}
      </div>
    `;
  },
});

export default LayoutGrid;
```

#### 11.1.4 Logic Primitive Example

```typescript
import { defineLogic, Schema, Port, Constraint } from '@primitivelayers/sdk';

const TaskExtractor = defineLogic({
  id: 'task-extractor',
  version: '1.0.0',

  intent: Intent.create({
    primary: 'extract-tasks-from-data',
    description: 'Extracts actionable tasks from unstructured data (emails, notes, etc.)',
    categories: ['data-processing', 'extraction', 'ai'],
    capabilities: ['extract-tasks', 'prioritize-tasks', 'deduplicate'],
  }),

  schema: {
    config: Schema.object({
      source: Schema.enum(['email-inbox', 'notes', 'slack', 'custom'])
        .required()
        .describe('Data source to extract tasks from'),
      filter: Schema.enum(['all', 'unread', 'flagged', 'recent'])
        .default('all'),
      max_tasks: Schema.integer().min(1).max(100).default(20),
      include_context: Schema.boolean().default(true)
        .describe('Whether to include source context with each task'),
    }),

    inputPorts: [
      Port.input('raw_data', Schema.array(Schema.object({
        id: Schema.string(),
        content: Schema.string(),
        timestamp: Schema.dateTime(),
        metadata: Schema.object({}).optional(),
      }))).optional().describe('Custom data source input'),
    ],

    outputPorts: [
      Port.output('tasks', Schema.array(Schema.object({
        id: Schema.string(),
        title: Schema.string(),
        priority: Schema.enum(['high', 'medium', 'low']),
        due_date: Schema.dateTime().optional(),
        source_ref: Schema.string(),
        context: Schema.string().optional(),
      }))).describe('Extracted task items'),
    ],
  },

  constraints: Constraint.builder()
    .allowedIn('layout-*', 'root')
    .build(),

  execute: async (config, ports, context) => {
    const rawData = ports.raw_data || await context.fetchSource(config.source, {
      filter: config.filter,
    });

    const tasks = await context.ai.extract({
      prompt: 'Extract actionable tasks from the following data',
      data: rawData,
      schema: TaskExtractor.schema.outputPorts[0].type_schema,
      max_items: config.max_tasks,
    });

    return { tasks };
  },
});

export default TaskExtractor;
```

#### 11.1.5 Server Setup

```typescript
import { createPrimitiveLayersServer } from '@primitivelayers/sdk/server';
import MetricCard from './primitives/metric-card';
import LayoutGrid from './primitives/layout-grid';
import TimeseriesChart from './primitives/timeseries-chart';
import TaskExtractor from './primitives/task-extractor';
import TaskList from './primitives/task-list';

const server = createPrimitiveLayersServer({
  app: {
    name: 'MyDashboardApp',
    version: '3.2.1',
    description: 'A composable dashboard application',
  },

  primitives: [
    MetricCard,
    LayoutGrid,
    TimeseriesChart,
    TaskExtractor,
    TaskList,
  ],

  options: {
    renderTargets: ['html', 'json-tree', 'web-component'],
    maxCompositionDepth: 10,
    maxPrimitivesPerComposition: 100,
    enableMCP: true,
    corsOrigins: ['*'],
  },

  // Enterprise features
  policies: [
    {
      id: 'max-complexity',
      rule: (composition) => composition.nodeCount <= 50,
      message: 'Composition exceeds maximum complexity (50 primitives)',
    },
  ],

  authentication: {
    required: false,
    provider: 'jwt',
    publicKey: process.env.JWT_PUBLIC_KEY,
  },
});

// Express integration
import express from 'express';
const app = express();
app.use('/.well-known/primitivelayers', server.middleware());
app.listen(3000);

// Or standalone
server.listen(3000);
```

### 11.2 Go SDK

#### 11.2.1 Module Structure

```
github.com/primitivelayers/sdk-go
├── core/           # Core types and interfaces
├── define/         # Primitive definition API
├── compose/        # Composition building API
├── validate/       # Server-side validation
├── server/         # Chi/Echo middleware integration
└── testing/        # Test utilities
```

#### 11.2.2 Primitive Definition with Struct Tags

```go
package primitives

import (
	pl "github.com/primitivelayers/sdk-go/core"
	"github.com/primitivelayers/sdk-go/define"
)

// MetricCardConfig defines configuration for the metric card primitive.
type MetricCardConfig struct {
	Metric       string           `pl:"required" json:"metric" description:"The metric identifier to display"`
	Label        *string          `json:"label,omitempty" description:"Display label for the metric"`
	Format       MetricFormat     `json:"format" default:"number" description:"How to format the metric value"`
	ShowTrend    bool             `json:"show_trend" default:"false"`
	TrendPeriod  TrendPeriod      `json:"trend_period" default:"day"`
	ShowSparkline bool            `json:"show_sparkline" default:"false"`
	Threshold    *ThresholdConfig `json:"threshold,omitempty"`
	Size         PrimitiveSize    `json:"size" default:"medium"`
}

type MetricFormat string

const (
	FormatNumber     MetricFormat = "number"
	FormatCurrency   MetricFormat = "currency"
	FormatPercentage MetricFormat = "percentage"
	FormatDuration   MetricFormat = "duration"
	FormatBytes      MetricFormat = "bytes"
)

type ThresholdConfig struct {
	Warning   *float64 `json:"warning,omitempty"`
	Critical  *float64 `json:"critical,omitempty"`
	Direction string   `json:"direction" default:"above"`
}

type MetricData struct {
	Value         float64     `json:"value"`
	PreviousValue *float64    `json:"previous_value,omitempty"`
	History       []DataPoint `json:"history,omitempty"`
}

type DataPoint struct {
	Timestamp string  `json:"timestamp"` // ISO 8601
	Value     float64 `json:"value"`
}

type MetricSelection struct {
	MetricID     string  `json:"metric_id"`
	CurrentValue float64 `json:"current_value"`
}

var MetricCard = define.Primitive(define.PrimitiveOpts{
	ID:      "metric-card",
	Version: "1.2.0",
	Kind:    pl.KindUI,
	Intent: pl.Intent{
		Primary:      "display-single-metric",
		Description:  "Displays a single numeric metric with trend",
		Categories:   []string{"visualization", "metrics", "dashboard"},
		Capabilities: []string{"render-metric", "show-trend", "show-sparkline"},
	},
	Config: MetricCardConfig{},
	InputPorts: []pl.Port{
		{Name: "data", Description: "External data input", Schema: MetricData{}},
	},
	OutputPorts: []pl.Port{
		{Name: "selected_metric", Description: "Selected metric output", Schema: MetricSelection{}},
	},
	Constraints: define.Constraints(
		define.AllowedIn("layout-*", "dashboard-*"),
		define.MaxInstances(20),
		define.Requires("data-source", pl.RelAncestor),
	),
})
```

#### 11.2.3 Server Setup (Chi)

```go
package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	plserver "github.com/primitivelayers/sdk-go/server"
	"myapp/primitives"
)

func main() {
	pl := plserver.New(plserver.Config{
		AppName:    "MyDashboardApp",
		AppVersion: "3.2.1",
		EnableMCP:  true,
	})
	pl.Register(primitives.MetricCard)
	pl.Register(primitives.LayoutGrid)
	pl.Register(primitives.TimeseriesChart)

	r := chi.NewRouter()
	r.Mount("/.well-known/primitivelayers", pl.Handler())

	log.Println("Listening on :3000")
	http.ListenAndServe(":3000", r)
}
```

---

## 12. CLI Tool Design

### 12.1 Overview

The PrimitiveLayers CLI (`pl`) is the primary developer interface for creating, validating, testing, and publishing primitives. It is distributed as a standalone Go binary and an npm wrapper (`@primitivelayers/cli`).

### 12.2 Installation

```bash
# npm (recommended)
npm install -g @primitivelayers/cli

# Go
go install github.com/primitivelayers/cli/cmd/pl@latest

# Homebrew
brew install primitivelayers/tap/pl
```

### 12.3 Command Reference

#### 12.3.1 `pl init`

Initialize a new PrimitiveLayers project.

```bash
pl init [project-name] [options]

Options:
  --template <template>   Project template (basic, dashboard, email-client)
  --sdk <sdk>             SDK language (typescript, go)
  --package-manager       Package manager (npm, yarn, pnpm, bun)
  --registry <url>        Custom registry URL
  --no-git                Skip git initialization

Example:
  pl init my-dashboard --template dashboard --sdk typescript

Output:
  my-dashboard/
  ├── package.json
  ├── pl.config.ts          # PrimitiveLayers configuration
  ├── tsconfig.json
  ├── src/
  │   ├── primitives/
  │   │   ├── index.ts      # Primitive exports
  │   │   └── example.ts    # Example primitive
  │   ├── server.ts          # Server setup
  │   └── tests/
  │       └── compositions/
  │           └── example.test.ts
  ├── schemas/                # Generated schemas (gitignored)
  └── .primitivelayers/       # Local cache
```

#### 12.3.2 `pl define`

Create a new primitive definition.

```bash
pl define <name> [options]

Options:
  --kind <kind>           Primitive kind (ui, logic, layout, data-source, transformer)
  --intent <intent>       Primary intent identifier
  --interactive           Interactive mode with prompts
  --from-component <file> Generate from existing React/Lit/WC component

Example:
  pl define metric-card --kind ui --intent display-single-metric

  # Interactive mode
  pl define --interactive

  # From existing component
  pl define --from-component src/components/MetricCard.tsx
```

#### 12.3.3 `pl validate`

Validate primitive definitions and compositions.

```bash
pl validate [options]

Options:
  --primitives            Validate all primitive definitions (default)
  --composition <file>    Validate a specific composition file
  --strict                Enable strict mode (warnings become errors)
  --json                  Output in JSON format for CI/CD
  --fix                   Auto-fix simple issues (missing defaults, etc.)

Example:
  # Validate all primitives
  pl validate

  # Validate a composition
  pl validate --composition test/compositions/dashboard.json

  # CI mode
  pl validate --strict --json

Output (success):
  ✓ metric-card (v1.2.0) — valid
  ✓ timeseries-chart (v2.0.0) — valid
  ✓ layout-grid (v1.0.0) — valid
  ✓ layout-stack (v1.0.0) — valid

  All 4 primitives valid.

Output (failure):
  ✗ metric-card (v1.2.0)
    ERROR [schema]: config.metric is required but has no description
    ERROR [constraint]: allowed_in references "dashboard-panel" which
                        is not defined in this project
    WARN  [intent]: No examples provided for intent "display-single-metric"

  1 of 4 primitives invalid.
```

#### 12.3.4 `pl test`

Run composition tests.

```bash
pl test [options]

Options:
  --file <pattern>        Test file glob pattern
  --watch                 Watch mode
  --coverage              Generate coverage report
  --snapshot              Update snapshots
  --agent-sim             Run agent simulation tests
  --json                  Output in JSON format

Example:
  pl test
  pl test --file "**/*.composition-test.ts"
  pl test --agent-sim --coverage
```

#### 12.3.5 `pl publish`

Publish primitives to a registry.

```bash
pl publish [options]

Options:
  --registry <url>        Registry URL (default: https://registry.primitivelayers.dev)
  --tag <tag>             Publish tag (latest, beta, canary)
  --dry-run               Preview without publishing
  --access <access>       Access level (public, restricted)
  --otp <code>            One-time password for 2FA

Example:
  # Publish to public registry
  pl publish

  # Publish beta to private registry
  pl publish --registry https://registry.internal.example.com --tag beta

  # Dry run
  pl publish --dry-run

Output:
  Publishing @example-corp/dashboard-primitives@1.2.0...
  ✓ Validated 6 primitives
  ✓ Generated schemas
  ✓ Checked version compatibility (no breaking changes)
  ✓ Published to registry.primitivelayers.dev
  ✓ Available at: https://registry.primitivelayers.dev/@example-corp/dashboard-primitives
```

#### 12.3.6 `pl version`

Manage primitive versions.

```bash
pl version [bump-type] [options]

Options:
  bump-type               major | minor | patch | prerelease
  --check                 Check for breaking changes without bumping
  --diff <version>        Compare current with specific version
  --json                  Output in JSON format

Example:
  # Check for breaking changes
  pl version --check

  Output:
    Comparing v1.2.0 → current...
    ┌────────────────────────────┬────────────┬───────────────────────┐
    │ Change                     │ Severity   │ Primitive             │
    ├────────────────────────────┼────────────┼───────────────────────┤
    │ Added config.show_sparkline│ minor      │ metric-card           │
    │ Added event threshold-...  │ minor      │ metric-card           │
    │ Changed config.format enum │ MAJOR      │ timeseries-chart      │
    └────────────────────────────┴────────────┴───────────────────────┘

    Recommended bump: MAJOR (1 breaking change detected)

  # Bump version
  pl version major
```

#### 12.3.7 `pl compat-matrix`

Generate a compatibility matrix.

```bash
pl compat-matrix [options]

Options:
  --format <format>       Output format (html, json, markdown, ascii)
  --output <file>         Output file path
  --include-external      Include primitives from registry dependencies

Example:
  pl compat-matrix --format markdown

Output:
  ## Composition Compatibility Matrix

  |                  | metric-card | timeseries | layout-grid | layout-stack | data-source |
  |------------------|-------------|------------|-------------|--------------|-------------|
  | metric-card      | —           | sibling    | child ✓     | child ✓      | requires    |
  | timeseries-chart | sibling     | —          | child ✓     | child ✓      | requires    |
  | layout-grid      | parent ✓    | parent ✓   | nested ✓    | nested ✓     | child ✓     |
  | layout-stack     | parent ✓    | parent ✓   | nested ✓    | nested ✓     | child ✓     |
  | data-source      | ancestor    | ancestor   | parent ✓    | parent ✓     | —           |
```

#### 12.3.8 `pl serve`

Start a local development server with discovery endpoints.

```bash
pl serve [options]

Options:
  --port <port>           Port number (default: 4200)
  --host <host>           Host (default: localhost)
  --open                  Open browser
  --playground            Enable composition playground UI

Example:
  pl serve --playground --port 4200

Output:
  PrimitiveLayers Dev Server
  ├─ Discovery: http://localhost:4200/.well-known/primitivelayers/discover
  ├─ Playground: http://localhost:4200/playground
  ├─ MCP: http://localhost:4200/.well-known/mcp
  └─ 6 primitives loaded

  Watching for changes...
```

### 12.4 Configuration File

```typescript
// pl.config.ts
import { defineConfig } from '@primitivelayers/cli';

export default defineConfig({
  // Project settings
  name: '@example-corp/dashboard-primitives',
  version: '1.2.0',

  // Primitive sources
  primitives: {
    include: ['src/primitives/**/*.ts'],
    exclude: ['**/*.test.ts', '**/*.spec.ts'],
  },

  // Build settings
  build: {
    outDir: 'dist',
    schemaDir: 'schemas',
    generateTypes: true,
    target: ['esm', 'cjs'],
  },

  // Registry
  registry: {
    url: 'https://registry.primitivelayers.dev',
    scope: '@example-corp',
  },

  // Validation
  validation: {
    strict: true,
    requireDescriptions: true,
    requireExamples: true,
    requireIntentCategories: true,
  },

  // Testing
  testing: {
    compositionDir: 'test/compositions',
    snapshotDir: 'test/snapshots',
    coverageThreshold: {
      primitives: 80,
      constraints: 90,
    },
  },

  // Dev server
  serve: {
    port: 4200,
    enablePlayground: true,
    enableMCP: true,
  },
});
```

---

## 13. Data Model

### 13.1 Entity-Relationship Diagram

```
┌──────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│    Publisher      │     │    Primitive      │     │    Version      │
│──────────────────│     │──────────────────│     │─────────────────│
│ id (PK)          │     │ id (PK)          │     │ id (PK)         │
│ name             │────►│ publisher_id(FK) │────►│ primitive_id(FK)│
│ display_name     │  1:N│ name             │  1:N│ version         │
│ email            │     │ kind             │     │ schema (JSON)   │
│ verified         │     │ description      │     │ constraints     │
│ created_at       │     │ created_at       │     │ intent (JSON)   │
│ plan             │     │ updated_at       │     │ metadata (JSON) │
│ org_id           │     │ latest_version   │     │ published_at    │
│ api_key_hash     │     │ deprecated       │     │ deprecated      │
└──────────────────┘     │ tags []          │     │ download_count  │
                         │ visibility       │     │ bundle_hash     │
                         └──────────────────┘     │ bundle_size     │
                                                  └────────┬────────┘
                                                           │
                                                           │ 1:N
                                                           ▼
                         ┌──────────────────┐     ┌─────────────────┐
                         │   Composition    │     │ CompatEntry     │
                         │──────────────────│     │─────────────────│
                         │ id (PK)          │     │ id (PK)         │
                         │ name             │     │ version_a (FK)  │
                         │ tree (JSON)      │     │ version_b (FK)  │
                         │ created_by       │     │ compatible      │
                         │ created_at       │     │ relationship    │
                         │ updated_at       │     │ notes           │
                         │ app_id           │     │ checked_at      │
                         │ valid            │     └─────────────────┘
                         │ render_cache     │
                         │ policy_result    │
                         └──────────────────┘
```

### 13.2 Database Schema

```sql
-- Publishers (registry accounts)
CREATE TABLE publishers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100) UNIQUE NOT NULL,  -- @org-name
    display_name    VARCHAR(200) NOT NULL,
    email           VARCHAR(255) NOT NULL,
    verified        BOOLEAN DEFAULT FALSE,
    plan            VARCHAR(20) DEFAULT 'free',    -- free, pro, enterprise
    org_id          UUID REFERENCES organizations(id),
    api_key_hash    VARCHAR(255),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Primitives
CREATE TABLE primitives (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    publisher_id    UUID NOT NULL REFERENCES publishers(id),
    name            VARCHAR(100) NOT NULL,         -- metric-card
    qualified_name  VARCHAR(200) UNIQUE NOT NULL,   -- @org/metric-card
    kind            VARCHAR(20) NOT NULL,
    description     TEXT,
    latest_version  VARCHAR(30),
    deprecated      BOOLEAN DEFAULT FALSE,
    visibility      VARCHAR(20) DEFAULT 'public',  -- public, private, unlisted
    tags            TEXT[] DEFAULT '{}',
    download_count  BIGINT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT valid_kind CHECK (kind IN ('ui', 'logic', 'layout',
        'data-source', 'transformer', 'composite'))
);

CREATE INDEX idx_primitives_publisher ON primitives(publisher_id);
CREATE INDEX idx_primitives_kind ON primitives(kind);
CREATE INDEX idx_primitives_tags ON primitives USING GIN(tags);
CREATE INDEX idx_primitives_name ON primitives(name);

-- Primitive Versions
CREATE TABLE primitive_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    primitive_id    UUID NOT NULL REFERENCES primitives(id),
    version         VARCHAR(30) NOT NULL,
    schema_json     JSONB NOT NULL,                -- full PrimitiveSchema
    constraints_json JSONB,                        -- CompositionConstraints
    intent_json     JSONB NOT NULL,                -- IntentDeclaration
    metadata_json   JSONB,                         -- PrimitiveMetadata
    lifecycle_json  JSONB,                         -- LifecycleHooks
    bundle_url      VARCHAR(500),                  -- CDN URL for rendered bundle
    bundle_hash     VARCHAR(64),                   -- SHA-256
    bundle_size     INTEGER,                       -- bytes
    source_url      VARCHAR(500),                  -- source code URL
    readme          TEXT,
    deprecated      BOOLEAN DEFAULT FALSE,
    superseded_by   VARCHAR(30),
    published_at    TIMESTAMPTZ DEFAULT NOW(),
    download_count  BIGINT DEFAULT 0,

    UNIQUE(primitive_id, version)
);

CREATE INDEX idx_versions_primitive ON primitive_versions(primitive_id);
CREATE INDEX idx_versions_published ON primitive_versions(published_at);

-- Compatibility Entries (which versions work together)
CREATE TABLE compatibility_entries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version_a_id    UUID NOT NULL REFERENCES primitive_versions(id),
    version_b_id    UUID NOT NULL REFERENCES primitive_versions(id),
    compatible      BOOLEAN NOT NULL,
    relationship    VARCHAR(20),                   -- parent, child, sibling, ancestor
    notes           TEXT,
    auto_checked    BOOLEAN DEFAULT TRUE,
    checked_at      TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(version_a_id, version_b_id, relationship)
);

-- Saved Compositions
CREATE TABLE compositions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(200),
    description     TEXT,
    tree_json       JSONB NOT NULL,                -- CompositionTree
    app_id          VARCHAR(200),                  -- which app this composition is for
    created_by      VARCHAR(200),                  -- user or agent identifier
    agent_id        VARCHAR(200),                  -- which agent created this
    valid           BOOLEAN,
    validation_result JSONB,
    render_cache    JSONB,                         -- cached rendered output
    policy_result   JSONB,                         -- enterprise policy evaluation
    tags            TEXT[] DEFAULT '{}',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_compositions_app ON compositions(app_id);
CREATE INDEX idx_compositions_creator ON compositions(created_by);

-- Audit Log (enterprise)
CREATE TABLE audit_log (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type      VARCHAR(50) NOT NULL,          -- compose.validate, compose.render, etc.
    actor           VARCHAR(200) NOT NULL,          -- user or agent
    actor_type      VARCHAR(20) NOT NULL,           -- human, agent
    resource_type   VARCHAR(50) NOT NULL,           -- composition, primitive
    resource_id     UUID,
    details         JSONB,
    ip_address      INET,
    timestamp       TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_audit_timestamp ON audit_log(timestamp);
CREATE INDEX idx_audit_actor ON audit_log(actor);
CREATE INDEX idx_audit_event ON audit_log(event_type);

-- Enterprise Policies
CREATE TABLE composition_policies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL REFERENCES organizations(id),
    name            VARCHAR(200) NOT NULL,
    description     TEXT,
    rules_json      JSONB NOT NULL,                -- policy rules
    enabled         BOOLEAN DEFAULT TRUE,
    priority        INTEGER DEFAULT 0,
    created_by      VARCHAR(200),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);
```

### 13.3 Key JSON Document Shapes

#### Composition Tree (stored in `compositions.tree_json`)

```json
{
  "root": {
    "primitive": "layout-grid",
    "version": "1.0.0",
    "instance_id": "inst_001",
    "config": { "columns": 2, "gap": "16px" },
    "children": [
      {
        "slot": "default",
        "primitive": "metric-card",
        "version": "1.2.0",
        "instance_id": "inst_002",
        "config": { "metric": "revenue", "format": "currency" }
      }
    ]
  },
  "data_pipes": [
    {
      "from": { "instance_id": "inst_003", "port": "tasks" },
      "to": { "instance_id": "inst_004", "port": "items" }
    }
  ],
  "metadata": {
    "name": "Sprint Dashboard",
    "created_by": "agent:claude-4",
    "tags": ["sprint", "dashboard"]
  }
}
```

---

## 14. API Design

### 14.1 API Overview

PrimitiveLayers exposes three API surfaces:

1. **Discovery API** — Served by each PrimitiveLayers-enabled application
2. **Composition API** — Served by each application (validate, render, save)
3. **Registry API** — Served by the hosted registry (publish, search, download)

### 14.2 Discovery API

Base path: `/.well-known/primitivelayers`

| Endpoint | Method | Description | Auth |
|---|---|---|---|
| `/discover` | GET | App manifest with primitive summary | Optional |
| `/primitives` | GET | List all primitives (paginated) | Optional |
| `/primitives/{id}` | GET | Full primitive definition | Optional |
| `/primitives/{id}/schema` | GET | Schema only | Optional |
| `/primitives/{id}/versions` | GET | Version history | Optional |
| `/constraints` | GET | All constraints | Optional |
| `/constraints/{id}` | GET | Constraints for one primitive | Optional |

**Query Parameters for `/primitives`:**

| Parameter | Type | Description |
|---|---|---|
| `kind` | string | Filter by kind (ui, logic, layout, etc.) |
| `intent` | string | Filter by intent pattern (glob) |
| `tag` | string | Filter by tag |
| `page` | integer | Page number (default: 1) |
| `per_page` | integer | Items per page (default: 20, max: 100) |
| `search` | string | Full-text search across names, descriptions, intents |

### 14.3 Composition API

Base path: `/.well-known/primitivelayers/compose`

#### POST `/validate`

```typescript
// Request
interface ValidateRequest {
  composition: CompositionTree;
  options?: {
    strict?: boolean;         // Treat warnings as errors
    check_data_types?: boolean; // Enable type checking on data pipes
    resolve_versions?: boolean; // Resolve semver ranges to specific versions
    policy_context?: {         // Enterprise policy context
      user_role?: string;
      team?: string;
      security_tier?: string;
    };
  };
}

// Response (200 OK)
interface ValidateResponse {
  valid: boolean;
  errors: ValidationError[];
  warnings: ValidationWarning[];
  resolved_versions?: Record<string, string>;
  composition_id?: string;    // If valid, an ID for the validated composition
}

interface ValidationError {
  code: string;               // e.g., "CONSTRAINT_VIOLATION", "TYPE_MISMATCH"
  path: string;               // JSONPath to the error location
  message: string;
  primitive?: string;
  constraint?: string;
  suggestion?: string;
}
```

#### POST `/render`

```typescript
// Request
interface RenderRequest {
  composition_id?: string;    // From validation result
  composition?: CompositionTree; // Or provide directly (will validate first)
  format: 'html' | 'json-tree' | 'web-component';
  options?: {
    theme?: string;
    locale?: string;
    viewport?: { width: number; height: number };
    streaming?: boolean;
  };
}

// Response (200 OK)
interface RenderResponse {
  format: string;
  content: string;            // HTML string, or JSON-serialized component tree
  assets?: {
    css: string[];            // CSS URLs
    js: string[];             // JS URLs
  };
  metadata?: {
    render_time_ms: number;
    primitive_count: number;
    total_bundle_size: number;
  };
}
```

#### POST `/save`

```typescript
// Request
interface SaveRequest {
  composition: CompositionTree;
  name?: string;
  description?: string;
  tags?: string[];
}

// Response (201 Created)
interface SaveResponse {
  composition_id: string;
  url: string;
}
```

### 14.4 Registry API

Base URL: `https://registry.primitivelayers.dev/api/v1`

| Endpoint | Method | Description | Auth |
|---|---|---|---|
| `/publish` | POST | Publish a primitive set | Required |
| `/packages` | GET | Search packages | None |
| `/packages/{qualified_name}` | GET | Get package details | None |
| `/packages/{name}/versions` | GET | List versions | None |
| `/packages/{name}/versions/{v}` | GET | Get specific version | None |
| `/packages/{name}/versions/{v}/schema` | GET | Get schema | None |
| `/packages/{name}/versions/{v}/bundle` | GET | Download bundle | None |
| `/packages/{name}/compat` | GET | Compatibility matrix | None |
| `/users/me` | GET | Current user info | Required |
| `/orgs/{org}/members` | GET | Organization members | Required |

#### POST `/publish`

```typescript
// Request (multipart/form-data)
interface PublishRequest {
  manifest: PrimitiveManifest;     // JSON manifest
  bundle: Blob;                     // Compiled bundle (tarball)
  readme?: string;                  // README content
  tag?: string;                     // 'latest' | 'beta' | 'canary'
}

// Response (201 Created)
interface PublishResponse {
  package: {
    qualified_name: string;         // @org/package-name
    version: string;
    primitives: Array<{
      id: string;
      version: string;
      kind: string;
    }>;
    bundle_url: string;
    published_at: string;
  };
  compatibility: {
    breaking_changes: BreakingChange[];
    new_features: string[];
  };
}
```

#### GET `/packages`

```typescript
// Query Parameters
interface SearchParams {
  q?: string;              // Full-text search
  kind?: string;           // Filter by primitive kind
  intent?: string;         // Filter by intent
  tags?: string[];         // Filter by tags
  publisher?: string;      // Filter by publisher
  sort?: 'relevance' | 'downloads' | 'updated' | 'created';
  page?: number;
  per_page?: number;
}

// Response
interface SearchResponse {
  total: number;
  page: number;
  per_page: number;
  results: Array<{
    qualified_name: string;
    description: string;
    latest_version: string;
    kind: string;
    intent: string;
    tags: string[];
    publisher: string;
    downloads: number;
    updated_at: string;
  }>;
}
```

### 14.5 Validation API (Client-Side)

The SDK includes a client-side validation module for offline/pre-flight validation:

```typescript
import { createValidator } from '@primitivelayers/sdk/validate';

const validator = createValidator({
  primitives: [MetricCard, LayoutGrid, TimeseriesChart],
});

const result = validator.validate({
  root: {
    primitive: 'layout-grid',
    config: { columns: 2 },
    children: [
      {
        slot: 'default',
        primitive: 'metric-card',
        config: { metric: 'revenue' },
      },
    ],
  },
  data_pipes: [],
});

console.log(result.valid);   // true
console.log(result.errors);  // []
```

---

## 15. Reference Implementations

### 15.1 Reference Implementation 1: Composable Email Client

#### 15.1.1 Overview

A fully PrimitiveLayers-enabled email client that demonstrates how agents can transform an email application into a task list, calendar view, or communication graph.

#### 15.1.2 Primitive Set

| Primitive ID | Kind | Intent | Description |
|---|---|---|---|
| `email-list` | ui | display-email-list | Scrollable list of emails with search and filters |
| `email-detail` | ui | display-email-content | Full email content with attachments |
| `compose-pane` | ui | compose-new-email | Email composition form |
| `thread-view` | ui | display-email-thread | Threaded conversation view |
| `task-extractor` | logic | extract-tasks-from-data | AI-powered task extraction from email content |
| `task-list` | ui | display-task-items | Interactive task list with checkboxes |
| `calendar-view` | ui | display-calendar-events | Calendar showing events extracted from emails |
| `contact-graph` | ui | display-relationship-graph | Network graph of communication patterns |
| `email-data-source` | data-source | provide-email-data | Connects to email backend (IMAP/API) |
| `search-bar` | ui | search-filter-data | Universal search with faceted filtering |
| `label-manager` | ui | manage-categorization | Label/folder management |
| `layout-split` | layout | split-view-horizontal | Side-by-side split view |
| `layout-tabs` | layout | tabbed-navigation | Tab-based view switching |
| `layout-stack` | layout | vertical-stack | Vertically stacked children |
| `notification-badge` | ui | display-notification-count | Unread/notification counter |

#### 15.1.3 Default Composition (Traditional Email)

```json
{
  "root": {
    "primitive": "email-data-source",
    "config": { "provider": "imap", "sync_interval": 30 },
    "children": [
      {
        "slot": "content",
        "primitive": "layout-split",
        "config": { "ratio": "30:70", "resizable": true },
        "children": [
          {
            "slot": "left",
            "primitive": "layout-stack",
            "children": [
              {
                "slot": "default",
                "primitive": "search-bar",
                "config": { "placeholder": "Search emails..." }
              },
              {
                "slot": "default",
                "primitive": "email-list",
                "config": { "show_preview": true, "group_by": "date" }
              }
            ]
          },
          {
            "slot": "right",
            "primitive": "email-detail",
            "config": { "show_attachments": true, "show_thread": true }
          }
        ]
      }
    ]
  },
  "data_pipes": [
    {
      "from": { "instance_id": "email-data-source", "port": "emails" },
      "to": { "instance_id": "email-list", "port": "items" }
    },
    {
      "from": { "instance_id": "email-list", "port": "selected" },
      "to": { "instance_id": "email-detail", "port": "email" }
    }
  ]
}
```

#### 15.1.4 Agent-Composed: Task View

When user says "Show me my tasks from emails":

```json
{
  "root": {
    "primitive": "email-data-source",
    "config": { "provider": "imap" },
    "children": [
      {
        "slot": "content",
        "primitive": "layout-stack",
        "children": [
          {
            "slot": "default",
            "primitive": "task-extractor",
            "config": {
              "source": "email-inbox",
              "filter": "unread",
              "max_tasks": 50
            }
          },
          {
            "slot": "default",
            "primitive": "task-list",
            "config": {
              "sortable": true,
              "checkable": true,
              "group_by": "priority"
            }
          }
        ]
      }
    ]
  },
  "data_pipes": [
    {
      "from": { "instance_id": "email-data-source", "port": "emails" },
      "to": { "instance_id": "task-extractor", "port": "raw_data" }
    },
    {
      "from": { "instance_id": "task-extractor", "port": "tasks" },
      "to": { "instance_id": "task-list", "port": "items" }
    }
  ]
}
```

#### 15.1.5 Agent-Composed: Communication Graph

When user says "Show me who I communicate with most":

```json
{
  "root": {
    "primitive": "email-data-source",
    "config": { "provider": "imap" },
    "children": [
      {
        "slot": "content",
        "primitive": "layout-stack",
        "children": [
          {
            "slot": "default",
            "primitive": "search-bar",
            "config": { "placeholder": "Filter contacts..." }
          },
          {
            "slot": "default",
            "primitive": "contact-graph",
            "config": {
              "time_range": "90d",
              "min_interactions": 3,
              "layout": "force-directed",
              "show_frequency": true
            }
          }
        ]
      }
    ]
  },
  "data_pipes": [
    {
      "from": { "instance_id": "email-data-source", "port": "emails" },
      "to": { "instance_id": "contact-graph", "port": "communications" }
    }
  ]
}
```

### 15.2 Reference Implementation 2: Composable Dashboard Tool

#### 15.2.1 Overview

A dashboard application where every widget is a composable primitive. Agents can reconfigure the dashboard layout, add/remove widgets, change data sources, and create entirely new views.

#### 15.2.2 Primitive Set

| Primitive ID | Kind | Intent | Description |
|---|---|---|---|
| `metric-card` | ui | display-single-metric | Single KPI metric with trend |
| `timeseries-chart` | ui | display-time-series | Line/bar/area chart over time |
| `data-table` | ui | display-tabular-data | Sortable, filterable data table |
| `pie-chart` | ui | display-proportion | Pie/donut chart for proportions |
| `heatmap` | ui | display-heatmap | Heatmap visualization |
| `filter-bar` | ui | filter-data-source | Global filter controls |
| `date-range-picker` | ui | select-date-range | Date range selection |
| `alert-list` | ui | display-alerts | List of active alerts/warnings |
| `api-data-source` | data-source | fetch-api-data | REST/GraphQL data fetcher |
| `websocket-source` | data-source | stream-realtime-data | WebSocket real-time data |
| `csv-data-source` | data-source | import-csv-data | CSV file data import |
| `aggregator` | transformer | aggregate-data | Group-by, sum, avg transformations |
| `layout-grid` | layout | grid-layout | Responsive grid |
| `layout-tabs` | layout | tabbed-layout | Tabbed sections |
| `layout-stack` | layout | vertical-stack | Vertical stack |
| `layout-sidebar` | layout | sidebar-layout | Main content + sidebar |
| `export-pdf` | logic | export-to-pdf | Export composition to PDF |
| `export-csv` | logic | export-to-csv | Export data to CSV |
| `auto-refresh` | logic | schedule-refresh | Periodic data refresh |

#### 15.2.3 Agent-Composed: Sales Dashboard

When user says "Build me a sales dashboard with revenue, conversion rate, and a pipeline chart":

```json
{
  "root": {
    "primitive": "api-data-source",
    "config": {
      "url": "/api/sales",
      "method": "GET",
      "refresh_interval": 60
    },
    "children": [
      {
        "slot": "content",
        "primitive": "layout-stack",
        "children": [
          {
            "slot": "default",
            "primitive": "filter-bar",
            "config": {
              "filters": [
                { "field": "date_range", "type": "date-range" },
                { "field": "region", "type": "select" },
                { "field": "product", "type": "multi-select" }
              ]
            }
          },
          {
            "slot": "default",
            "primitive": "layout-grid",
            "config": { "columns": 3, "gap": "16px" },
            "children": [
              {
                "slot": "default",
                "primitive": "metric-card",
                "config": {
                  "metric": "total_revenue",
                  "label": "Total Revenue",
                  "format": "currency",
                  "show_trend": true,
                  "trend_period": "month"
                }
              },
              {
                "slot": "default",
                "primitive": "metric-card",
                "config": {
                  "metric": "conversion_rate",
                  "label": "Conversion Rate",
                  "format": "percentage",
                  "show_trend": true,
                  "threshold": { "warning": 2.0, "critical": 1.0, "direction": "below" }
                }
              },
              {
                "slot": "default",
                "primitive": "metric-card",
                "config": {
                  "metric": "avg_deal_size",
                  "label": "Avg Deal Size",
                  "format": "currency",
                  "show_sparkline": true
                }
              }
            ]
          },
          {
            "slot": "default",
            "primitive": "timeseries-chart",
            "config": {
              "metrics": ["daily_revenue", "daily_deals"],
              "range": "30d",
              "chart_type": "bar",
              "stacked": false
            }
          }
        ]
      }
    ]
  },
  "data_pipes": [
    {
      "from": { "instance_id": "api-data-source", "port": "data" },
      "to": { "instance_id": "filter-bar", "port": "data" }
    },
    {
      "from": { "instance_id": "filter-bar", "port": "filtered_data" },
      "to": { "instance_id": "metric-card-revenue", "port": "data" }
    },
    {
      "from": { "instance_id": "filter-bar", "port": "filtered_data" },
      "to": { "instance_id": "metric-card-conversion", "port": "data" }
    },
    {
      "from": { "instance_id": "filter-bar", "port": "filtered_data" },
      "to": { "instance_id": "metric-card-deal-size", "port": "data" }
    },
    {
      "from": { "instance_id": "filter-bar", "port": "filtered_data" },
      "to": { "instance_id": "timeseries-chart", "port": "data" }
    }
  ]
}
```

---

## 16. Non-Functional Requirements

### 16.1 Performance Requirements

| Metric | Target | Measurement |
|---|---|---|
| **Primitive discovery latency** | < 100ms (p95) | Time from GET /discover to full response |
| **Schema fetch latency** | < 50ms (p95) | Time to fetch a single primitive schema |
| **Composition validation** | < 50ms for 10 primitives, < 200ms for 50, < 1s for 100 | Server-side validation time |
| **Composition rendering** | < 200ms for 10 primitives, < 500ms for 50 | Server-side render time |
| **Client-side validation** | < 10ms for 10 primitives, < 50ms for 50 | In-browser validation (SDK) |
| **Primitive load time** | < 100ms per primitive (lazy loaded) | Time to load and instantiate a single primitive in browser |
| **Total bundle size (runtime)** | < 50KB gzipped | Core runtime without primitives |
| **Per-primitive bundle size** | < 20KB gzipped (avg), < 50KB (max) | Individual primitive bundles |
| **Registry API latency** | < 200ms (p95) | Search and publish operations |
| **Registry availability** | 99.9% uptime | Monthly availability |
| **Data pipe throughput** | > 1000 updates/second | Reactive data flow between primitives |

### 16.2 Scalability Requirements

| Dimension | Target |
|---|---|
| **Primitives per application** | Up to 500 registered primitives |
| **Primitives per composition** | Up to 100 primitive instances |
| **Composition depth** | Up to 15 levels of nesting |
| **Concurrent compositions** | Up to 10,000 per application |
| **Registry packages** | Up to 1,000,000 published packages |
| **Registry concurrent requests** | Up to 50,000 requests/second |
| **Data pipe connections** | Up to 200 pipes per composition |

### 16.3 Reliability Requirements

| Requirement | Target |
|---|---|
| **Graceful degradation** | If a primitive fails to load, the composition renders without it with a placeholder |
| **Composition idempotency** | Same composition input always produces the same validation and render result |
| **Schema backward compatibility** | All v1.x schemas remain valid when runtime upgrades to v1.y (y > x) |
| **Registry consistency** | Published versions are immutable; cannot be overwritten or deleted (only deprecated) |

### 16.4 Accessibility Requirements

| Requirement | Standard |
|---|---|
| **WCAG compliance** | All UI primitives must meet WCAG 2.1 AA |
| **Keyboard navigation** | All interactive primitives must be fully keyboard navigable |
| **Screen reader support** | All UI primitives must include ARIA labels and roles |
| **Focus management** | Compositions must maintain logical focus order |
| **Color contrast** | All primitive themes must meet minimum contrast ratios |

### 16.5 Internationalization

| Requirement | Description |
|---|---|
| **RTL support** | Layout primitives must support right-to-left languages |
| **Locale-aware formatting** | Number, date, currency formatting respects locale |
| **Translatable strings** | All user-facing strings in primitives support i18n keys |
| **Unicode support** | Full Unicode support in all text fields and schemas |

---

## 17. Tech Stack Recommendations

**Architecture: Go backend + TypeScript frontend SDK.** Go for backend services (discovery server, registry, CLI, composition validation). TypeScript remains for the browser-side SDK and rendering runtime (unavoidable — browsers run JavaScript). Go SDK replaces Rust SDK for server-side consumers.

### 17.1 Core Runtime

| Component | Recommendation | Rationale |
|---|---|---|
| **Rendering engine** | Lit 3.x (Web Components) | 5KB gzipped, framework-agnostic, excellent perf |
| **Schema format** | JSON Schema 2020-12 | Industry standard, extensive tooling, agent-friendly |
| **Protocol transport** | HTTP/REST + JSON | Universal, cacheable, proxy-friendly |
| **MCP transport** | JSON-RPC 2.0 over Streamable HTTP | MCP-compatible, Anthropic standard |
| **Serialization** | JSON (primary), MessagePack (binary option) | JSON for readability, msgpack for perf |
| **State management** | Signals (Preact Signals / TC39 proposal) | Reactive, lightweight, composable |

### 17.2 TypeScript SDK (Browser-Side)

| Component | Recommendation | Rationale |
|---|---|---|
| **Language** | TypeScript 5.x | Type inference for schema generation; required for browser environments |
| **Build tool** | tsup (esbuild-based) | Fast builds, ESM + CJS output |
| **Schema generation** | ts-json-schema-generator | TS types → JSON Schema |
| **Validation** | Zod (internal) + Ajv (JSON Schema) | Zod for DX, Ajv for spec compliance |
| **Testing** | Vitest | Fast, TypeScript-native |
| **HTTP client** | undici (Node) / fetch (browser) | Standards-based |

### 17.3 Go SDK (Server-Side)

| Component | Recommendation | Rationale |
|---|---|---|
| **Language** | Go 1.22+ | Performance, single-binary deployment, excellent server-side ecosystem |
| **Schema validation** | xeipuv/gojsonschema | JSON Schema validation from Go types |
| **Serialization** | encoding/json + json-iterator | Standard library + high-performance option |
| **HTTP server** | Chi | Lightweight, idiomatic, middleware-friendly |
| **Discovery server** | Chi + net/http | Go-native HTTP serving for /primitives/* endpoints |

### 17.4 CLI

| Component | Recommendation | Rationale |
|---|---|---|
| **Language** | Go | Single binary, cross-platform, fast startup |
| **Argument parsing** | cobra + viper | Industry standard Go CLI framework |
| **Terminal UI** | charmbracelet/bubbletea | Rich interactive CLI output |
| **File watching** | fsnotify | Dev server watch mode |

### 17.5 Registry

| Component | Recommendation | Rationale |
|---|---|---|
| **Application server** | Go (Chi) | High throughput, single binary, same language as CLI |
| **Database** | PostgreSQL 16+ | JSONB for schemas, full-text search |
| **Search** | PostgreSQL full-text + pg_trgm | Simple, low-ops for MVP |
| **Object storage** | S3 / R2 (Cloudflare) | Primitive bundles |
| **CDN** | Cloudflare / Fastly | Global primitive delivery |
| **Cache** | Redis / Valkey | Session cache, rate limiting |
| **Auth** | OAuth 2.1 / JWT | Standard, MCP-compatible |

### 17.6 Infrastructure

| Component | Recommendation | Rationale |
|---|---|---|
| **Container runtime** | Docker / Fly.io / Railway | Simple deployment |
| **CI/CD** | GitHub Actions | Dogfooding (founder is ex-GitHub) |
| **Monitoring** | OpenTelemetry + Grafana | Open source, extensible |
| **Error tracking** | Sentry | Industry standard |
| **Documentation** | Docusaurus | Developer-friendly, versioned |

---

## 18. Security Model

### 18.1 Threat Model

```
┌─────────────────────────────────────────────────────────────┐
│                     Threat Landscape                         │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐  │
│  │ Malicious    │  │ Supply Chain │  │ Agent Injection  │  │
│  │ Primitive    │  │ Attack       │  │ Attack           │  │
│  │              │  │              │  │                  │  │
│  │ XSS, data   │  │ Compromised  │  │ Agent tricks     │  │
│  │ exfiltration │  │ registry     │  │ user into bad    │  │
│  │ via crafted  │  │ package      │  │ compositions     │  │
│  │ primitive    │  │              │  │                  │  │
│  └──────────────┘  └──────────────┘  └──────────────────┘  │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐  │
│  │ Composition  │  │ Data Pipe    │  │ Privilege        │  │
│  │ Bomb         │  │ Leakage      │  │ Escalation       │  │
│  │              │  │              │  │                  │  │
│  │ Deeply       │  │ Sensitive    │  │ Agent accesses   │  │
│  │ nested comp  │  │ data flows   │  │ restricted       │  │
│  │ causes DoS   │  │ to untrusted │  │ primitives       │  │
│  │              │  │ primitive    │  │                  │  │
│  └──────────────┘  └──────────────┘  └──────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### 18.2 Primitive Sandboxing

#### 18.2.1 Browser Sandbox (UI Primitives)

Each UI primitive runs in an isolated context:

```
┌─────────────────────────────────────────────┐
│                Sandbox Boundary              │
│                                             │
│  ┌──────────────────────────────────────┐   │
│  │ Shadow DOM                           │   │
│  │  - Style isolation                   │   │
│  │  - DOM encapsulation                 │   │
│  │  - No access to parent DOM           │   │
│  └──────────────────────────────────────┘   │
│                                             │
│  ┌──────────────────────────────────────┐   │
│  │ Content Security Policy              │   │
│  │  - No inline scripts                 │   │
│  │  - No eval()                         │   │
│  │  - Restricted fetch origins          │   │
│  └──────────────────────────────────────┘   │
│                                             │
│  ┌──────────────────────────────────────┐   │
│  │ API Restrictions                     │   │
│  │  - No direct DOM access outside      │   │
│  │  - No localStorage/sessionStorage    │   │
│  │  - No window.location mutation       │   │
│  │  - Communication via message ports   │   │
│  └──────────────────────────────────────┘   │
└─────────────────────────────────────────────┘
```

#### 18.2.2 Server Sandbox (Logic Primitives)

Logic primitives run in isolated execution contexts:

```typescript
// Server-side sandbox configuration
const sandboxConfig = {
  // Resource limits
  maxExecutionTime: 5000,      // 5 second timeout
  maxMemory: 50 * 1024 * 1024, // 50MB memory limit
  maxOutputSize: 1024 * 1024,  // 1MB output limit

  // Network restrictions
  allowedOrigins: ['https://api.example.com'],
  blockPrivateNetworks: true,

  // File system
  fileSystemAccess: 'none',    // no file system access

  // API restrictions
  disallowedAPIs: ['child_process', 'cluster', 'dgram'],
};
```

### 18.3 Permission Model

```typescript
interface PrimitivePermissions {
  // Data access
  data_access: {
    read: string[];      // Which data sources can be read
    write: string[];     // Which data sources can be written
  };

  // Network
  network: {
    allowed_origins: string[];   // Allowed fetch origins
    allow_websocket: boolean;
  };

  // Capabilities
  capabilities: {
    can_store_data: boolean;     // Can persist data
    can_send_notifications: boolean;
    can_access_clipboard: boolean;
    can_use_camera: boolean;
    can_use_geolocation: boolean;
  };

  // Composition
  composition: {
    max_children: number;
    allowed_child_kinds: string[];
    can_modify_parent: boolean;  // Always false for untrusted
  };
}
```

### 18.4 Supply Chain Security

| Measure | Implementation |
|---|---|
| **Package signing** | All published packages are signed with publisher's key |
| **Integrity hashes** | SHA-256 hash of every bundle stored in registry |
| **Provenance** | SLSA Level 2 — verifiable build provenance |
| **Vulnerability scanning** | Automated scanning on publish |
| **Dependency auditing** | `pl audit` command checks for known vulnerabilities |
| **Lockfile** | `pl.lock` pins exact versions and hashes |
| **Transparency log** | Append-only log of all publish events |

### 18.5 Enterprise Security Features

| Feature | Description |
|---|---|
| **SSO/SAML** | Federated authentication for registry access |
| **RBAC** | Role-based access for primitives and compositions |
| **Security tiers** | Primitives tagged with security classification |
| **Network policies** | Restrict which registries can be used |
| **Audit logging** | All composition and discovery events logged |
| **Data residency** | Private registry with geo-fenced storage |
| **Vulnerability alerts** | Email/webhook alerts for CVEs in used primitives |

---

## 19. Testing Framework

### 19.1 Overview

The PrimitiveLayers testing framework enables developers to verify:
1. Individual primitive correctness
2. Composition validity
3. Agent interaction patterns
4. Rendering output
5. Performance characteristics

### 19.2 Test Types

#### 19.2.1 Primitive Unit Tests

```typescript
import { test, expect } from '@primitivelayers/testing';
import MetricCard from '../primitives/metric-card';

test('MetricCard accepts valid config', () => {
  const result = MetricCard.validateConfig({
    metric: 'revenue',
    format: 'currency',
    show_trend: true,
  });
  expect(result.valid).toBe(true);
});

test('MetricCard rejects invalid format', () => {
  const result = MetricCard.validateConfig({
    metric: 'revenue',
    format: 'invalid_format',
  });
  expect(result.valid).toBe(false);
  expect(result.errors[0].path).toBe('config.format');
});

test('MetricCard renders with data', async () => {
  const output = await MetricCard.render(
    { metric: 'revenue', format: 'currency' },
    { data: { value: 42000, previous_value: 38000 } },
  );
  expect(output).toContainHTML('<pl-metric-card');
  expect(output).toContainText('$42,000');
});
```

#### 19.2.2 Composition Tests

```typescript
import { compositionTest, expect } from '@primitivelayers/testing';
import * as primitives from '../primitives';

compositionTest('Grid with metric cards is valid', {
  primitives: Object.values(primitives),
  composition: {
    root: {
      primitive: 'layout-grid',
      config: { columns: 2 },
      children: [
        {
          slot: 'default',
          primitive: 'metric-card',
          config: { metric: 'revenue' },
        },
        {
          slot: 'default',
          primitive: 'metric-card',
          config: { metric: 'users' },
        },
      ],
    },
    data_pipes: [],
  },
  expect: (result) => {
    expect(result.valid).toBe(true);
    expect(result.warnings).toHaveLength(0);
  },
});

compositionTest('MetricCard outside layout is invalid', {
  primitives: Object.values(primitives),
  composition: {
    root: {
      primitive: 'metric-card',
      config: { metric: 'revenue' },
    },
    data_pipes: [],
  },
  expect: (result) => {
    expect(result.valid).toBe(false);
    expect(result.errors[0].code).toBe('CONSTRAINT_VIOLATION');
  },
});
```

#### 19.2.3 Data Pipe Type Tests

```typescript
import { pipeTest, expect } from '@primitivelayers/testing';

pipeTest('TaskExtractor output matches TaskList input', {
  from: { primitive: 'task-extractor', port: 'tasks' },
  to: { primitive: 'task-list', port: 'items' },
  expect: (result) => {
    expect(result.compatible).toBe(true);
  },
});

pipeTest('MetricCard output incompatible with TaskList input', {
  from: { primitive: 'metric-card', port: 'selected_metric' },
  to: { primitive: 'task-list', port: 'items' },
  expect: (result) => {
    expect(result.compatible).toBe(false);
    expect(result.reason).toContain('type mismatch');
  },
});
```

#### 19.2.4 Agent Simulation Tests

```typescript
import { agentSimulation, expect } from '@primitivelayers/testing';
import * as primitives from '../primitives';

agentSimulation('Agent discovers and composes dashboard', {
  primitives: Object.values(primitives),

  agent: async (client) => {
    // Step 1: Discover primitives
    const manifest = await client.discover();
    expect(manifest.primitives.count).toBeGreaterThan(0);

    // Step 2: Find relevant primitives
    const uiPrimitives = manifest.primitives.summary
      .filter(p => p.kind === 'ui');
    expect(uiPrimitives.length).toBeGreaterThan(0);

    // Step 3: Get schemas
    const metricSchema = await client.getSchema('metric-card');
    expect(metricSchema.config.required).toContain('metric');

    // Step 4: Get constraints
    const constraints = await client.getConstraints();
    expect(constraints).toBeDefined();

    // Step 5: Build and validate composition
    const composition = client.buildComposition({
      root: {
        primitive: 'layout-grid',
        config: { columns: 2 },
        children: [
          { slot: 'default', primitive: 'metric-card', config: { metric: 'revenue' } },
        ],
      },
    });

    const validation = await client.validate(composition);
    expect(validation.valid).toBe(true);

    // Step 6: Render
    const rendered = await client.render(composition, { format: 'html' });
    expect(rendered.content).toBeTruthy();
    expect(rendered.metadata.primitive_count).toBe(2);
  },
});
```

#### 19.2.5 Snapshot Tests

```typescript
import { snapshotTest } from '@primitivelayers/testing';

snapshotTest('Dashboard composition renders consistently', {
  composition: './test/fixtures/dashboard.json',
  format: 'json-tree',
  name: 'dashboard-snapshot',
});
// Generates/compares: test/snapshots/dashboard-snapshot.snap
```

### 19.3 Coverage Reporting

```bash
pl test --coverage

Output:
  Primitive Coverage:
  ┌──────────────────┬────────────┬─────────────┬──────────────┐
  │ Primitive        │ Composed   │ Constraints  │ Ports Tested │
  ├──────────────────┼────────────┼─────────────┼──────────────┤
  │ metric-card      │ ✓ 8 times  │ 4/4 (100%)  │ 2/2 (100%)   │
  │ timeseries-chart │ ✓ 3 times  │ 3/4 (75%)   │ 1/2 (50%)    │
  │ layout-grid      │ ✓ 12 times │ 5/5 (100%)  │ 0/0 (N/A)    │
  │ task-extractor   │ ✓ 2 times  │ 2/2 (100%)  │ 2/2 (100%)   │
  │ task-list        │ ✓ 2 times  │ 2/3 (67%)   │ 1/1 (100%)   │
  └──────────────────┴────────────┴─────────────┴──────────────┘

  Overall: 87% constraint coverage, 82% port coverage
```

---

## 20. Milestones & Phases

### 20.1 Phase 1: MVP (Months 1–3)

**Goal**: Core framework that enables defining, validating, and discovering primitives.

| Milestone | Deliverables | Success Criteria |
|---|---|---|
| **M1.1: Core Schema** (Week 1-3) | Primitive meta-schema, JSON Schema validation, basic types | Can define a primitive as JSON and validate it |
| **M1.2: TypeScript SDK** (Week 3-6) | `definePrimitive()`, `Schema.*`, `Constraint.*` builders | Can define primitives in TypeScript with full type inference |
| **M1.3: Discovery Protocol** (Week 5-8) | `/.well-known/primitivelayers/discover`, primitive listing, schema endpoints | Agent can discover primitives via HTTP |
| **M1.4: Composition Validation** (Week 7-10) | Constraint solver, type checker, validation API | Compositions are validated with clear error messages |
| **M1.5: CLI MVP** (Week 9-12) | `pl init`, `pl define`, `pl validate`, `pl serve` | Developer can scaffold project and validate locally |
| **M1.6: Reference Implementation** (Week 10-12) | Dashboard primitive set (5 primitives) | Working demo of agent composing a dashboard |

**MVP Definition of Done**:
- [ ] Developer can define 5+ primitives in TypeScript
- [ ] Agent can discover primitives via standard protocol
- [ ] Agent can validate compositions (10+ primitives, 3+ levels deep)
- [ ] CLI can scaffold, validate, and serve locally
- [ ] One reference implementation (dashboard) works end-to-end
- [ ] Documentation site with getting-started guide

### 20.2 Phase 2: Beta (Months 4–6)

**Goal**: Complete framework with rendering, registry, and Go SDK.

| Milestone | Deliverables | Success Criteria |
|---|---|---|
| **M2.1: Composition Rendering** (Week 13-16) | Server-side rendering, HTML/JSON/WC output, sandboxing | Compositions render to usable output |
| **M2.2: Data Pipe System** (Week 15-18) | Typed ports, data pipes, reactive updates, transforms | Data flows between primitives correctly |
| **M2.3: Registry MVP** (Week 17-20) | Publish, search, download APIs; hosted at primitivelayers.dev | Developers can publish and discover packages |
| **M2.4: Go SDK** (Week 18-22) | Go struct tags for primitive definition, Chi server integration | Can define primitives in Go |
| **M2.5: Testing Framework** (Week 20-24) | Composition tests, agent simulation, coverage, snapshots | Developers can test primitive composability |
| **M2.6: Email Client Reference** (Week 22-24) | Email client primitive set (15 primitives), 3 agent compositions | Email app morphs between email, task, calendar views |

**Beta Definition of Done**:
- [ ] Compositions render to HTML/Web Components
- [ ] Data flows between primitives via typed pipes
- [ ] Registry is live with public publishing
- [ ] Go SDK supports primitive definition and server-side composition
- [ ] Testing framework covers all test types
- [ ] Two reference implementations working
- [ ] 10+ external developers in beta program

### 20.3 Phase 3: GA (Months 7–12)

**Goal**: Production-ready with enterprise features, performance, and ecosystem.

| Milestone | Deliverables | Success Criteria |
|---|---|---|
| **M3.1: Enterprise Governance** (Week 25-30) | Policy engine, RBAC, audit logging, SSO | Enterprise admin can control agent compositions |
| **M3.2: Private Registry** (Week 28-32) | Self-hosted registry, Docker/Helm, air-gap support | Enterprise can run internal registry |
| **M3.3: Performance Optimization** (Week 30-36) | Lazy loading, bundle splitting, caching, CDN delivery | Meets all NFR performance targets |
| **M3.4: MCP Deep Integration** (Week 32-38) | MCP server mode, tool discovery, OAuth flow | PrimitiveLayers works as MCP server |
| **M3.5: Ecosystem Tooling** (Week 36-42) | VS Code extension, playground, compat matrix UI | Developer productivity tools |
| **M3.6: Version Compatibility** (Week 38-44) | Automated breaking change detection, migration guides | Developers can upgrade with confidence |
| **M3.7: GA Launch** (Week 44-48) | Public launch, docs, blog posts, YC demo day | Production-ready framework |

### 20.4 Timeline Visualization

```
Month  1    2    3    4    5    6    7    8    9   10   11   12
      ├────├────├────├────├────├────├────├────├────├────├────├────┤
      │         MVP          │        Beta          │          GA           │
      │                      │                      │                      │
  M1.1 ████                  │                      │                      │
  M1.2   ████████            │                      │                      │
  M1.3      ████████         │                      │                      │
  M1.4        ████████       │                      │                      │
  M1.5           ████████    │                      │                      │
  M1.6             ██████    │                      │                      │
      │                      │                      │                      │
  M2.1                       ████████               │                      │
  M2.2                         ████████             │                      │
  M2.3                           ████████           │                      │
  M2.4                            ██████████        │                      │
  M2.5                               ██████████     │                      │
  M2.6                                  ██████      │                      │
      │                      │                      │                      │
  M3.1                                              ████████████           │
  M3.2                                                ██████████           │
  M3.3                                                  ████████████       │
  M3.4                                                    ████████████     │
  M3.5                                                        ████████████ │
  M3.6                                                          ████████████
  M3.7                                                               ██████
```

---

## 21. Success Metrics & KPIs

### 21.1 North Star Metric

**Compositions per week**: The number of valid primitive compositions created by agents and users across all PrimitiveLayers-enabled applications.

### 21.2 Developer Adoption Metrics

| Metric | MVP Target (M3) | Beta Target (M6) | GA Target (M12) |
|---|---|---|---|
| GitHub stars | 500 | 3,000 | 10,000 |
| npm weekly downloads (SDK) | 100 | 2,000 | 20,000 |
| Registered publishers | 5 | 50 | 500 |
| Published primitive packages | 10 | 200 | 5,000 |
| CLI installs (total) | 200 | 5,000 | 50,000 |
| Discord/community members | 50 | 500 | 5,000 |
| Contributors (external) | 5 | 30 | 200 |

### 21.3 Ecosystem Growth Metrics

| Metric | MVP Target | Beta Target | GA Target |
|---|---|---|---|
| Total primitives in registry | 20 | 500 | 10,000 |
| Unique primitive intents | 10 | 100 | 1,000 |
| Average primitives per package | 5 | 8 | 10 |
| Cross-package compositions | 0 | 50 | 5,000 |

### 21.4 Agent Usage Metrics

| Metric | MVP Target | Beta Target | GA Target |
|---|---|---|---|
| Discovery requests/week | 100 | 10,000 | 500,000 |
| Validation requests/week | 50 | 5,000 | 200,000 |
| Render requests/week | 20 | 2,000 | 100,000 |
| Unique agent clients | 5 | 50 | 500 |
| Composition success rate | 60% | 80% | 90% |

### 21.5 Business Metrics

| Metric | Beta Target | GA Target | Year 2 Target |
|---|---|---|---|
| Hosted registry subscribers | 5 | 50 | 500 |
| MRR (monthly recurring revenue) | $500 | $10,000 | $200,000 |
| Enterprise customers | 0 | 2 | 20 |
| ARR (annual recurring revenue) | $6,000 | $120,000 | $3,000,000 |

### 21.6 Quality Metrics

| Metric | Target |
|---|---|
| Composition validation accuracy | > 99% (no false positives) |
| SDK type inference coverage | > 95% of schema properties |
| Documentation coverage | 100% of public APIs |
| Test coverage (SDK) | > 90% |
| CLI command success rate | > 95% |
| Breaking change detection rate | > 99% |

---

## 22. Risks & Mitigations

### 22.1 Risk Matrix

| Risk | Probability | Impact | Risk Score | Mitigation |
|---|---|---|---|---|
| **Paradigm adoption risk** | High | High | 🔴 Critical | Start with reference implementations that show clear value; target early adopters already building for agents |
| **Specification complexity** | High | Medium | 🟠 High | Provide "Easy Mode" — minimal schema with progressive complexity; code generators from existing components |
| **MCP evolves incompatibly** | Medium | High | 🟠 High | Maintain MCP compatibility layer as separate module; engage with Anthropic/MCP community |
| **Chicken-and-egg problem** | High | High | 🔴 Critical | Build compelling reference implementations; seed registry with first-party primitives; provide migration tools from existing component libraries |
| **Agent capability limitations** | Medium | Medium | 🟡 Medium | Design protocol for current agent capabilities (structured JSON, not free-form); provide guardrails |
| **Performance overhead** | Medium | Medium | 🟡 Medium | Benchmark early and continuously; lazy loading; incremental rendering; WASM for compute-heavy validation |
| **Security concerns** | Medium | High | 🟠 High | Sandbox from day 1; security audit before GA; bug bounty program |
| **Funding/runway** | Medium | High | 🟠 High | Target YC for seed; show traction with open source adoption; enterprise pilots for revenue |
| **Ecosystem fragmentation** | Low | High | 🟡 Medium | Strong opinionation in spec; resist premature extension; governance model for protocol changes |
| **Key person risk** | Medium | Medium | 🟡 Medium | Document everything; open governance; build core team early |

### 22.2 Detailed Risk Analysis

#### 22.2.1 Paradigm Adoption Risk

**The risk**: Developers may not adopt the primitive-first model because it requires rethinking how software is structured.

**Mitigations**:
1. **Migration tools**: `pl define --from-component` generates primitive definitions from existing React/Lit/WC components, reducing the "rewrite" fear.
2. **Incremental adoption**: Applications can expose some components as primitives while keeping the rest traditional. Not all-or-nothing.
3. **Clear ROI**: Demonstrate that primitives reduce support tickets and eliminate forward-deployed engineering costs.
4. **Community building**: Technical blog posts (leveraging founder's blogging platform), conference talks, and workshops.
5. **Reference implementations**: Shipping two compelling examples (email client, dashboard) that show the transformative potential.

#### 22.2.2 Specification Complexity

**The risk**: The full primitive specification (schema, constraints, intents, data pipes, versioning) may overwhelm developers.

**Mitigations**:
1. **Progressive disclosure**: Start with minimal primitives (id + kind + config schema). Add constraints, intents, ports as needed.
2. **Code generators**: `pl define --interactive` walks developers through definition step-by-step.
3. **Templates**: `pl init --template` provides working examples for common patterns.
4. **Excellent documentation**: Every concept has a "Why?" section explaining the reasoning.
5. **VS Code extension**: IntelliSense, validation, and autocompletion for primitive definitions.

#### 22.2.3 Chicken-and-Egg Problem

**The risk**: Agents won't integrate without apps providing primitives; apps won't provide primitives without agent demand.

**Mitigations**:
1. **First-party reference apps**: Ship working email client and dashboard that agents can compose today.
2. **MCP bridge**: Any MCP-compatible agent can already compose PrimitiveLayers primitives via the MCP compatibility layer.
3. **Seed the registry**: Publish 100+ primitives covering common UI patterns (forms, tables, charts, layouts).
4. **Developer advocacy**: Partner with 5–10 SaaS companies to pilot primitive adoption.
5. **Framework adapters**: `pl define --from-component` converts existing React/Vue/Angular components, jumpstarting the ecosystem.

---

## 23. Open Questions & Glossary

### 23.1 Open Questions

| ID | Question | Context | Status |
|---|---|---|---|
| OQ-1 | Should primitives support server-side rendering by default, or is client-side rendering sufficient for MVP? | SSR adds complexity but improves performance and SEO. | **Defer to Beta** |
| OQ-2 | How should primitives handle real-time collaboration (multiple agents composing simultaneously)? | CRDTs? Operational transforms? Or simply last-write-wins? | **Open** |
| OQ-3 | Should the registry support private primitives in the free tier, or only in paid plans? | Impacts adoption (lower barrier) vs revenue (incentive to upgrade). | **Leaning: 5 free private** |
| OQ-4 | How do we handle primitives that require external API keys (e.g., a Maps primitive needing a Google Maps key)? | Secrets management adds complexity. | **Open** |
| OQ-5 | Should the composition protocol support WebSocket-based streaming for real-time data, or is polling sufficient? | Real-time dashboards need streaming; adds protocol complexity. | **Include in Beta** |
| OQ-6 | How deeply should we integrate with the MCP protocol? Separate server, or fully unified? | Full unification risks coupling to MCP's evolution. Separation risks fragmentation. | **Separate with compat layer** |
| OQ-7 | Should we support non-web rendering targets (mobile, CLI, desktop) in v1? | Broadens market but increases scope. | **Defer to post-GA** |
| OQ-8 | How do we handle primitive state persistence across sessions? | Agents may want compositions to persist even after browser closes. | **Server-side composition storage** |
| OQ-9 | Should the constraint system support runtime-evaluated constraints (dynamic constraints based on data)? | Adds power but makes validation harder. | **Open — prototype in Beta** |
| OQ-10 | What governance model should we use for protocol evolution? (BDFL, committee, RFC process) | Impacts community trust and protocol stability. | **RFC process after GA** |
| OQ-11 | Should primitives be able to declare "recommended companions" (soft constraints)? | Useful for agent suggestions but distinct from hard constraints. | **Include as optional field** |
| OQ-12 | How do we handle localization of primitive metadata (display names, descriptions)? | Multi-language support for global adoption. | **i18n keys in metadata** |

### 23.2 Glossary

| Term | Definition |
|---|---|
| **Primitive** | A self-describing, composable unit of software (UI component, business logic, data source, or layout) that includes machine-readable schemas, intent declarations, and composition constraints. The fundamental building block of PrimitiveLayers. |
| **Primitive Definition Document (PDD)** | The JSON document that fully describes a primitive: its schema, intent, constraints, metadata, and lifecycle hooks. Conforms to the PrimitiveLayers meta-schema. |
| **Composition** | A tree of primitive instances assembled together to form a complete interface or workflow. Compositions are validated against primitive constraints before rendering. |
| **Composition Tree** | The JSON data structure representing a composition: a root primitive with nested children, data pipes, and metadata. |
| **Intent** | A machine-readable declaration of what a primitive *does* semantically (e.g., "display-single-metric", "extract-tasks-from-data"). Enables agents to match user requests to primitives. |
| **Constraint** | A rule governing how primitives can be composed: which primitives can contain which, what dependencies exist, and what conflicts arise. Enforced by the composition engine. |
| **Data Pipe** | A typed connection between the output port of one primitive instance and the input port of another. Enables reactive data flow within compositions. |
| **Port** | A named, typed interface point on a primitive. Input ports receive data; output ports produce data. Ports have JSON Schema type definitions. |
| **Slot** | A named location within a layout or container primitive where child primitives can be placed. Slots can restrict which kinds of primitives they accept. |
| **Kind** | The category of a primitive: `ui` (visual), `logic` (behavior), `layout` (spatial arrangement), `data-source` (data provider), `transformer` (data transformation), or `composite` (pre-composed group). |
| **Agent Discovery Protocol (ADP)** | The REST/JSON protocol that agent clients use to discover, query, and compose primitives in a PrimitiveLayers-enabled application. Served at `/.well-known/primitivelayers/`. |
| **Registry** | The hosted (or self-hosted) service where developers publish primitive packages and agent developers discover them. Similar to npm for primitives. |
| **Publisher** | A developer or organization that publishes primitive packages to the registry. |
| **Composition Engine** | The server-side component that validates compositions against primitive constraints, resolves data pipes, and renders compositions to output (HTML, JSON, Web Components). |
| **Constraint Solver** | The algorithm within the composition engine that evaluates all composition constraints (parent-child, dependencies, conflicts, cardinality) and reports violations. |
| **Breaking Change** | A modification to a primitive definition that could cause existing compositions to become invalid: removing fields, changing types, or restricting constraints. Requires a major version bump. |
| **Compatibility Matrix** | A table showing which primitives can compose with which other primitives, generated from constraint analysis. |
| **Sandbox** | The isolation boundary around a primitive's execution context. Prevents primitives from accessing each other's state, the host DOM, or restricted APIs directly. |
| **Policy** | An enterprise-defined rule that restricts which compositions are allowed (e.g., "no cross-tier compositions", "only admin agents can use restricted primitives"). |
| **Audit Log** | A chronological record of all composition-related events (discovery, validation, rendering) for enterprise compliance and forensics. |
| **MCP (Model Context Protocol)** | An open protocol by Anthropic for integrating AI applications with external tools and resources. PrimitiveLayers extends MCP's model into the UI and composition layer. |
| **Semver** | Semantic Versioning (MAJOR.MINOR.PATCH). PrimitiveLayers uses semver for primitive versioning with automated breaking-change detection. |
| **Forward-Deployed Engineer** | A solutions engineer sent to work on-site with enterprise clients to customize software. PrimitiveLayers aims to replace most of this work with agent-driven composition. |
| **Primitive-First Software** | Software designed from the ground up to be consumed as composable primitives rather than fixed interfaces. The core design philosophy of PrimitiveLayers. |

---

## Appendix A: Primitive Definition Quick Reference

```typescript
// Minimal primitive (just config schema)
const SimplePrimitive = definePrimitive({
  id: 'simple-widget',
  version: '1.0.0',
  kind: 'ui',
  intent: { primary: 'display-simple-content', description: 'A simple widget' },
  schema: {
    config: Schema.object({
      title: Schema.string().required(),
      content: Schema.string(),
    }),
  },
  render: (config) => `<div><h3>${config.title}</h3><p>${config.content}</p></div>`,
});

// Full primitive (all features)
const FullPrimitive = definePrimitive({
  id: 'full-widget',
  version: '2.1.0',
  kind: 'ui',
  intent: {
    primary: 'display-complex-data',
    description: 'A fully featured widget with ports, slots, and constraints',
    categories: ['visualization', 'data'],
    capabilities: ['render-chart', 'export', 'filter'],
    examples: [{ description: 'Show revenue', config: { metric: 'revenue' } }],
  },
  schema: {
    config: Schema.object({ /* ... */ }),
    inputPorts: [Port.input('data', Schema.array(Schema.object({ /* ... */ })))],
    outputPorts: [Port.output('selection', Schema.object({ /* ... */ }))],
    events: [{ name: 'item-click', payload: Schema.object({ id: Schema.string() }) }],
    slots: [Slot.define('actions', { allowedKinds: ['ui'], maxChildren: 3 })],
  },
  constraints: Constraint.builder()
    .allowedIn('layout-*')
    .canContain('button-*', 'icon-*')
    .requires('data-source', { relationship: 'ancestor' })
    .conflictsWith('legacy-chart')
    .maxInstances(5)
    .build(),
  lifecycle: {
    onCompose: (ctx) => { /* initialize */ },
    onConfigChange: (ctx, prev, next) => { /* react to changes */ },
  },
  render: (config, ports, context) => { /* return HTML/template */ },
});
```

## Appendix B: Protocol Quick Reference

```
# Discovery
GET  /.well-known/primitivelayers/discover           → AppManifest
GET  /.well-known/primitivelayers/primitives          → PrimitiveList
GET  /.well-known/primitivelayers/primitives/{id}     → PrimitiveDefinition
GET  /.well-known/primitivelayers/constraints         → ConstraintMap

# Composition
POST /.well-known/primitivelayers/compose/validate    → ValidationResult
POST /.well-known/primitivelayers/compose/render      → RenderedOutput
POST /.well-known/primitivelayers/compose/save        → SavedComposition

# Real-time
WS   /.well-known/primitivelayers/events              → EventStream

# Registry
POST https://registry.primitivelayers.dev/api/v1/publish
GET  https://registry.primitivelayers.dev/api/v1/packages?q=...
GET  https://registry.primitivelayers.dev/api/v1/packages/{name}
GET  https://registry.primitivelayers.dev/api/v1/packages/{name}/versions/{v}
```

---

## Edge Cases & Error Handling

| ID | Scenario | Expected Behavior |
|----|----------|-------------------|
| EC-01 | **Composition passes validation but produces unusable UI** — An agent creates a valid composition with 20 metric cards in a 4-column grid, producing a scrollable mess | Add "usability warnings" to validation response: warn when >8 primitives of same type, when total primitive count exceeds grid capacity, or when layout would require scrolling beyond 2 viewport heights. Warnings are advisory, not blocking. |
| EC-02 | **Primitive render component crashes at runtime** — A primitive's React component throws an error during rendering | Composition engine catches render errors per-primitive using React error boundaries. Display fallback UI: "This widget encountered an error" with retry button. Other primitives in the composition continue rendering. Log error to publisher analytics. |
| EC-03 | **Discovery endpoint is unavailable** — Agent queries `/primitives/discover` but the app's server is down | Agent SDK implements retry with exponential backoff (3 attempts, 1s/2s/4s delays). If all retries fail, SDK returns cached primitive manifest if available (cache TTL: 1 hour). If no cache, return clear error: `DISCOVERY_UNAVAILABLE`. |
| EC-04 | **Deprecated primitive version in active compositions** — Publisher deprecates MetricCard v1.2.0, but 500 users have saved compositions using it | Deprecated primitives continue rendering for existing compositions. New compositions cannot use deprecated versions. Show deprecation warning in composition editor: "MetricCard v1.2.0 is deprecated — upgrade to v2.0.0." Auto-migration tool attempts to map v1 configs to v2 schemas. |
| EC-05 | **Cross-primitive event conflicts** — Two primitives both listen for the same event (e.g., `date_changed`) but expect different payload formats | Composition engine validates event contracts at composition time. If two primitives declare conflicting handlers for the same event, reject composition with error: `EVENT_CONTRACT_CONFLICT`. Primitives must explicitly declare event subscriptions in their schemas. |
| EC-06 | **Primitive with external dependencies is blocked by CSP** — A primitive loads a third-party script that the host app's Content Security Policy blocks | Primitive manifest declares external dependencies in a `dependencies.external` field. Composition engine validates CSP compatibility before applying. If blocked, return validation warning: "Primitive X requires external dependency Y which is blocked by your CSP." |

---

## Review Summary

**Review Date:** 2026-05-01
**Review Type:** Structured PRD Review (Completeness, Consistency, Ambiguity, Cross-PRD)

### Changes Made
1. **Added Edge Cases & Error Handling section** — 6 edge cases covering unusable compositions, render crashes, discovery failures, deprecation handling, event conflicts, and CSP blocking
2. **Added Security Model section** — primitive sandboxing (iframe isolation for untrusted primitives), permission model (primitives declare required permissions), supply chain security (registry signing, integrity verification)
3. **Added Glossary** — defines primitive, composition, composition engine, discovery protocol, composability constraint, primitive type (ui/logic/data/composite)
4. **Expanded Testing Strategy** — composition simulation testing, agent behavior testing (synthetic agent that generates random valid compositions), visual regression testing, accessibility testing for agent-composed UIs
5. **Ambiguity fixes** — "fast" → "<50ms discovery latency"; "lightweight" → "<20KB gzipped SDK bundle"; all NFRs specific
6. **Switched backend from TypeScript+Rust to Go.** TypeScript retained only for browser-side SDK (required). Go SDK replaces Rust SDK for server-side consumers.

### Cross-PRD Notes
- **PrimitiveLayers vs AgentRegistry (#2):** While AgentRegistry provides a registry for MCP tools (backend capabilities that agents call), PrimitiveLayers provides a framework for composable primitives (frontend/logic capabilities that agents rearrange). These are complementary layers of the agent-configurable software stack. AgentRegistry is for tool DISCOVERY; PrimitiveLayers is for interface COMPOSITION. An agent might use AgentRegistry to find a data source tool, then use PrimitiveLayers to compose a dashboard primitive that displays data from that tool.
- **MCP relationship:** PrimitiveLayers defines its own discovery protocol (`/primitives/*`) inspired by but distinct from MCP. MCP is for tool invocation (request-response); PrimitiveLayers' protocol is for capability enumeration and composition (query-compose-apply). The protocols are complementary, not competing.
- **"Agent" consistently defined** as "AI software agent" — same as FlowGraph, AgentRegistry, and Foundry

---

*End of Product Requirements Document*

*Document version: 1.0.0-draft*
*Total sections: 23 + 2 appendices*
*Status: Ready for engineering review*
