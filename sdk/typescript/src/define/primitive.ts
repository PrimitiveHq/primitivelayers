import {
  PrimitiveDefinition,
  PrimitiveKind,
  IntentDeclaration,
  CompositionConstraints,
  PrimitiveMetadata,
  LifecycleHooks,
  PrimitiveSchema,
} from '../core/types';
import { SchemaNode } from './schema';

/**
 * Options for defining a primitive
 */
export interface DefinePrimitiveOptions {
  id: string;
  version: string;
  kind: PrimitiveKind;
  intent: IntentDeclaration;
  schema: {
    config: SchemaNode;
    inputPorts?: Array<{ build(): { name: string; type_schema: Record<string, unknown>; required?: boolean; description?: string } }>;
    outputPorts?: Array<{ build(): { name: string; type_schema: Record<string, unknown>; required?: boolean; description?: string } }>;
    events?: Array<{
      name: string;
      payload?: SchemaNode;
      description?: string;
    }>;
    slots?: Array<{
      name: string;
      description?: string;
      allowedKinds?: PrimitiveKind[];
      maxChildren?: number;
      required?: boolean;
    }>;
  };
  constraints?: CompositionConstraints;
  metadata?: PrimitiveMetadata;
  lifecycle?: LifecycleHooks;
  render?: (config: Record<string, unknown>, ports: Record<string, unknown>, context: unknown) => unknown;
  execute?: (config: Record<string, unknown>, ports: Record<string, unknown>, context: unknown) => Promise<unknown>;
}

/**
 * Define a new primitive with full type safety
 */
export function definePrimitive(options: DefinePrimitiveOptions): PrimitiveDefinition {
  const schema: PrimitiveSchema = {
    config: options.schema.config.toJSON(),
  };

  if (options.schema.inputPorts) {
    schema.input_ports = options.schema.inputPorts.map(p => p.build());
  }

  if (options.schema.outputPorts) {
    schema.output_ports = options.schema.outputPorts.map(p => p.build());
  }

  if (options.schema.events) {
    schema.events = options.schema.events.map(e => ({
      name: e.name,
      payload_schema: e.payload?.toJSON(),
      description: e.description,
    }));
  }

  if (options.schema.slots) {
    schema.slots = options.schema.slots.map(s => ({
      name: s.name,
      description: s.description,
      allowed_kinds: s.allowedKinds?.map(String),
      max_children: s.maxChildren,
      required: s.required,
    }));
  }

  return {
    id: options.id,
    version: options.version,
    kind: options.kind,
    intent: options.intent,
    schema,
    constraints: options.constraints,
    metadata: options.metadata,
    lifecycle: options.lifecycle,
  };
}

/** Convenience function for layout primitives */
export function defineLayout(options: DefinePrimitiveOptions): PrimitiveDefinition {
  return definePrimitive({ ...options, kind: 'layout' });
}

/** Convenience function for logic primitives */
export function defineLogic(options: DefinePrimitiveOptions): PrimitiveDefinition {
  return definePrimitive({ ...options, kind: 'logic' });
}
