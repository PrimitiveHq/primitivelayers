import { CompositionConstraints, Relationship, RequirementConstraint } from '../core/types';

/**
 * Builder for composition constraints
 */
export class ConstraintBuilder {
  private _constraints: CompositionConstraints = {};

  canContain(...patterns: string[]): ConstraintBuilder {
    this._constraints.can_contain = [
      ...(this._constraints.can_contain || []),
      ...patterns,
    ];
    return this;
  }

  allowedIn(...patterns: string[]): ConstraintBuilder {
    this._constraints.allowed_in = [
      ...(this._constraints.allowed_in || []),
      ...patterns,
    ];
    return this;
  }

  requires(primitiveId: string, options?: { relationship?: Relationship }): ConstraintBuilder {
    const req: RequirementConstraint = {
      primitive_id: primitiveId,
      relationship: options?.relationship || 'anywhere',
    };
    this._constraints.requires = [
      ...(this._constraints.requires || []),
      req,
    ];
    return this;
  }

  conflictsWith(...primitiveIds: string[]): ConstraintBuilder {
    this._constraints.conflicts_with = [
      ...(this._constraints.conflicts_with || []),
      ...primitiveIds,
    ];
    return this;
  }

  maxInstances(n: number): ConstraintBuilder {
    this._constraints.max_instances = n;
    return this;
  }

  minChildren(n: number): ConstraintBuilder {
    this._constraints.min_children = n;
    return this;
  }

  maxChildren(n: number): ConstraintBuilder {
    this._constraints.max_children = n;
    return this;
  }

  build(): CompositionConstraints {
    return { ...this._constraints };
  }
}

/** Factory for constraint builder */
export const Constraint = {
  builder(): ConstraintBuilder {
    return new ConstraintBuilder();
  },
};
