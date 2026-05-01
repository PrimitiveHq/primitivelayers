import { describe, it, expect } from 'vitest';
import { createValidator, PrimitiveDefinition } from '../src';

const layoutGrid: PrimitiveDefinition = {
  id: 'layout-grid',
  version: '1.0.0',
  kind: 'layout',
  intent: { primary: 'arrange-children-in-grid' },
  schema: {},
  constraints: {
    can_contain: ['*'],
    allowed_in: ['layout-*', 'root'],
    min_children: 1,
    max_children: 50,
  },
};

const metricCard: PrimitiveDefinition = {
  id: 'metric-card',
  version: '1.2.0',
  kind: 'ui',
  intent: { primary: 'display-single-metric' },
  schema: {},
  constraints: {
    allowed_in: ['layout-*', 'dashboard-*'],
    max_instances: 20,
  },
};

const legacyChart: PrimitiveDefinition = {
  id: 'legacy-chart',
  version: '1.0.0',
  kind: 'ui',
  intent: { primary: 'display-legacy' },
  schema: {},
  constraints: {
    conflicts_with: ['timeseries-chart'],
  },
};

const timeseriesChart: PrimitiveDefinition = {
  id: 'timeseries-chart',
  version: '2.0.0',
  kind: 'ui',
  intent: { primary: 'display-time-series' },
  schema: {},
  constraints: {
    allowed_in: ['layout-*'],
  },
};

describe('Validator', () => {
  it('validates a valid composition', () => {
    const validator = createValidator({
      primitives: [layoutGrid, metricCard],
    });

    const result = validator.validate({
      root: {
        primitive: 'layout-grid',
        config: { columns: 2 },
        children: [
          { slot: 'default', primitive: 'metric-card', config: { metric: 'revenue' } },
          { slot: 'default', primitive: 'metric-card', config: { metric: 'users' } },
        ],
      },
    });

    expect(result.valid).toBe(true);
    expect(result.errors).toHaveLength(0);
  });

  it('rejects unknown primitives', () => {
    const validator = createValidator({ primitives: [layoutGrid] });

    const result = validator.validate({
      root: {
        primitive: 'nonexistent-widget',
      },
    });

    expect(result.valid).toBe(false);
    expect(result.errors[0].code).toBe('UNKNOWN_PRIMITIVE');
  });

  it('rejects primitives in wrong parent', () => {
    const dataSource: PrimitiveDefinition = {
      id: 'data-source',
      version: '1.0.0',
      kind: 'data-source',
      intent: { primary: 'provide-data' },
      schema: {},
    };

    const validator = createValidator({
      primitives: [dataSource, metricCard],
    });

    const result = validator.validate({
      root: {
        primitive: 'data-source',
        children: [
          { slot: 'content', primitive: 'metric-card', config: { metric: 'revenue' } },
        ],
      },
    });

    expect(result.valid).toBe(false);
    expect(result.errors.some(e => e.constraint === 'allowed_in')).toBe(true);
  });

  it('detects conflicts', () => {
    const validator = createValidator({
      primitives: [layoutGrid, legacyChart, timeseriesChart],
    });

    const result = validator.validate({
      root: {
        primitive: 'layout-grid',
        children: [
          { slot: 'default', primitive: 'legacy-chart' },
          { slot: 'default', primitive: 'timeseries-chart' },
        ],
      },
    });

    expect(result.valid).toBe(false);
    expect(result.errors.some(e => e.code === 'CONFLICT')).toBe(true);
  });

  it('enforces min_children', () => {
    const validator = createValidator({ primitives: [layoutGrid] });

    const result = validator.validate({
      root: {
        primitive: 'layout-grid',
        children: [],
      },
    });

    expect(result.valid).toBe(false);
    expect(result.errors.some(e => e.constraint === 'min_children')).toBe(true);
  });
});
