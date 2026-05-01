import { describe, it, expect } from 'vitest';
import { definePrimitive, Schema, Constraint, Intent, Port } from '../src';

describe('definePrimitive', () => {
  it('creates a valid UI primitive definition', () => {
    const MetricCard = definePrimitive({
      id: 'metric-card',
      version: '1.2.0',
      kind: 'ui',
      intent: Intent.create({
        primary: 'display-single-metric',
        description: 'Displays a single numeric metric',
        categories: ['visualization', 'metrics'],
      }),
      schema: {
        config: Schema.object({
          metric: Schema.string().required().describe('The metric identifier'),
          label: Schema.string().describe('Display label'),
          format: Schema.enum(['number', 'currency', 'percentage']).default('number'),
          show_trend: Schema.boolean().default(false),
        }),
        inputPorts: [
          Port.input('data', Schema.object({
            value: Schema.number().required(),
            previous_value: Schema.number(),
          })).describe('External data input'),
        ],
        outputPorts: [
          Port.output('selected_metric', Schema.object({
            metric_id: Schema.string().required(),
            current_value: Schema.number().required(),
          })).describe('Emitted when clicked'),
        ],
        events: [
          {
            name: 'metric-click',
            payload: Schema.object({
              metric_id: Schema.string(),
              value: Schema.number(),
            }),
            description: 'Fired when the metric card is clicked',
          },
        ],
      },
      constraints: Constraint.builder()
        .allowedIn('layout-*', 'dashboard-*')
        .maxInstances(20)
        .requires('data-source', { relationship: 'ancestor' })
        .build(),
      metadata: {
        display_name: 'Metric Card',
        tags: ['dashboard', 'metrics'],
        author: 'PrimitiveLayers Core',
        license: 'MIT',
      },
    });

    expect(MetricCard.id).toBe('metric-card');
    expect(MetricCard.version).toBe('1.2.0');
    expect(MetricCard.kind).toBe('ui');
    expect(MetricCard.intent.primary).toBe('display-single-metric');
    expect(MetricCard.schema.config).toBeDefined();
    expect((MetricCard.schema.config as Record<string,unknown>).type).toBe('object');
    expect(MetricCard.schema.input_ports).toHaveLength(1);
    expect(MetricCard.schema.output_ports).toHaveLength(1);
    expect(MetricCard.schema.events).toHaveLength(1);
    expect(MetricCard.constraints?.allowed_in).toEqual(['layout-*', 'dashboard-*']);
    expect(MetricCard.constraints?.max_instances).toBe(20);
  });

  it('creates a layout primitive', () => {
    const Grid = definePrimitive({
      id: 'layout-grid',
      version: '1.0.0',
      kind: 'layout',
      intent: Intent.create({
        primary: 'arrange-children-in-grid',
        description: 'Arranges child primitives in a grid',
      }),
      schema: {
        config: Schema.object({
          columns: Schema.integer().min(1).max(12).default(2),
          gap: Schema.string().default('16px'),
        }),
        slots: [
          {
            name: 'default',
            description: 'Grid items',
            allowedKinds: ['ui', 'layout', 'composite'],
            maxChildren: 50,
          },
        ],
      },
      constraints: Constraint.builder()
        .canContain('*')
        .allowedIn('layout-*', 'root')
        .minChildren(1)
        .maxChildren(50)
        .build(),
    });

    expect(Grid.kind).toBe('layout');
    expect(Grid.schema.slots).toHaveLength(1);
    expect(Grid.constraints?.min_children).toBe(1);
  });
});

describe('Schema builder', () => {
  it('generates correct JSON Schema for objects', () => {
    const schema = Schema.object({
      name: Schema.string().required().describe('The name'),
      age: Schema.integer().min(0).max(150),
      active: Schema.boolean().default(true),
    });

    const json = schema.toJSON();
    expect(json.type).toBe('object');
    expect((json as any).required).toEqual(['name']);
    expect((json as any).properties.name.type).toBe('string');
    expect((json as any).properties.age.type).toBe('integer');
  });

  it('generates correct JSON Schema for arrays', () => {
    const schema = Schema.array(
      Schema.object({
        timestamp: Schema.dateTime(),
        value: Schema.number(),
      })
    );

    const json = schema.toJSON();
    expect(json.type).toBe('array');
    expect((json as any).items.type).toBe('object');
  });

  it('generates correct enum schema', () => {
    const schema = Schema.enum(['small', 'medium', 'large']).default('medium');
    const json = schema.toJSON();
    expect(json.type).toBe('string');
    expect((json as any).enum).toEqual(['small', 'medium', 'large']);
    expect((json as any).default).toBe('medium');
  });
});
