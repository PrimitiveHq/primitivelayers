/**
 * Core types for PrimitiveLayers SDK
 */

/** Primitive kind categories */
export type PrimitiveKind = 'ui' | 'logic' | 'layout' | 'data-source' | 'transformer' | 'composite';

/** Relationship types for required primitives */
export type Relationship = 'ancestor' | 'sibling' | 'anywhere';

/** Intent declaration for a primitive */
export interface IntentDeclaration {
  primary: string;
  description?: string;
  categories?: string[];
  capabilities?: string[];
  examples?: IntentExample[];
}

export interface IntentExample {
  description: string;
  config: Record<string, unknown>;
}

/** Port definition for data connections */
export interface Port {
  name: string;
  type_schema: Record<string, unknown>;
  required?: boolean;
  description?: string;
}

/** Event that a primitive can emit */
export interface EventDeclaration {
  name: string;
  payload_schema?: Record<string, unknown>;
  description?: string;
}

/** Slot where child primitives can be placed */
export interface SlotDeclaration {
  name: string;
  description?: string;
  allowed_kinds?: string[];
  max_children?: number;
  required?: boolean;
}

/** Schema definition for a primitive */
export interface PrimitiveSchema {
  config?: Record<string, unknown>;
  input_ports?: Port[];
  output_ports?: Port[];
  events?: EventDeclaration[];
  slots?: SlotDeclaration[];
  state?: Record<string, unknown>;
}

/** Composition constraints */
export interface CompositionConstraints {
  can_contain?: string[];
  allowed_in?: string[];
  requires?: RequirementConstraint[];
  conflicts_with?: string[];
  max_instances?: number;
  min_children?: number;
  max_children?: number;
}

export interface RequirementConstraint {
  primitive_id: string;
  relationship: Relationship;
}

/** Lifecycle hooks */
export interface LifecycleHooks {
  on_compose?: string;
  on_decompose?: string;
  on_config_change?: string;
  on_data_receive?: string;
}

/** Primitive metadata */
export interface PrimitiveMetadata {
  display_name?: string;
  icon?: string;
  tags?: string[];
  author?: string;
  license?: string;
  repository?: string;
  documentation?: string;
  deprecated?: boolean;
  superseded_by?: string;
  min_runtime_version?: string;
}

/** Complete primitive definition */
export interface PrimitiveDefinition {
  id: string;
  version: string;
  kind: PrimitiveKind;
  intent: IntentDeclaration;
  schema: PrimitiveSchema;
  constraints?: CompositionConstraints;
  lifecycle?: LifecycleHooks;
  metadata?: PrimitiveMetadata;
}

/** Lightweight primitive summary for discovery */
export interface PrimitiveSummary {
  id: string;
  version: string;
  kind: PrimitiveKind;
  intent: string;
  description: string;
}

/** Composition tree types */
export interface CompositionTree {
  root: PrimitiveInstance;
  data_pipes?: DataPipe[];
  metadata?: CompositionMetadata;
}

export interface PrimitiveInstance {
  primitive: string;
  version?: string;
  config?: Record<string, unknown>;
  children?: ChildAssignment[];
  instance_id?: string;
}

export interface ChildAssignment {
  slot: string;
  primitive: string;
  version?: string;
  config?: Record<string, unknown>;
  children?: ChildAssignment[];
  instance_id?: string;
}

export interface DataPipe {
  from: PipeEndpoint;
  to: PipeEndpoint;
  transform?: PipeTransform;
}

export interface PipeEndpoint {
  instance_id: string;
  port: string;
}

export interface PipeTransform {
  type: 'map' | 'filter' | 'select' | 'custom';
  expression: string;
}

export interface CompositionMetadata {
  name?: string;
  description?: string;
  created_by?: string;
  tags?: string[];
}

/** Validation result types */
export interface ValidationResult {
  valid: boolean;
  errors: ValidationError[];
  warnings: ValidationWarning[];
  resolved_versions?: Record<string, string>;
  composition_id?: string;
}

export interface ValidationError {
  code: string;
  path: string;
  message: string;
  primitive?: string;
  constraint?: string;
  suggestion?: string;
}

export interface ValidationWarning {
  code: string;
  path: string;
  message: string;
  severity?: string;
}

/** Discovery response types */
export interface DiscoverResponse {
  protocol_version: string;
  app: {
    name: string;
    version: string;
    description?: string;
    publisher?: string;
  };
  runtime: {
    version: string;
    render_targets: string[];
    max_composition_depth: number;
    max_primitives_per_composition: number;
  };
  primitives: {
    count: number;
    list_url: string;
    summary: PrimitiveSummary[];
  };
  constraints_url: string;
  compose_url: string;
  authentication: {
    required: boolean;
    methods?: string[];
    scopes?: string[];
  };
}
