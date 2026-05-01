import {
  PrimitiveDefinition,
  CompositionTree,
  ValidationResult,
  ValidationError,
  ValidationWarning,
  ChildAssignment,
} from '../core/types';

/**
 * Client-side composition validator
 */
export class Validator {
  private primitives: Map<string, PrimitiveDefinition>;

  constructor(primitives: PrimitiveDefinition[]) {
    this.primitives = new Map();
    for (const p of primitives) {
      this.primitives.set(p.id, p);
    }
  }

  /**
   * Validate a composition tree against registered primitives
   */
  validate(tree: CompositionTree): ValidationResult {
    const errors: ValidationError[] = [];
    const warnings: ValidationWarning[] = [];
    const resolvedVersions: Record<string, string> = {};

    // Stage 1: Resolve primitives
    this.resolvePrimitive(tree.root, '$.root', errors, resolvedVersions);

    if (errors.length > 0) {
      return { valid: false, errors, warnings };
    }

    // Stage 2: Check constraints
    const instanceCounts = this.countInstances(tree.root);
    this.checkConstraints(tree.root, undefined, '$.root', errors, instanceCounts, tree);

    // Stage 3: Check data pipes
    if (tree.data_pipes) {
      this.checkDataPipes(tree, errors);
    }

    return {
      valid: errors.length === 0,
      errors,
      warnings,
      resolved_versions: resolvedVersions,
    };
  }

  private resolvePrimitive(
    instance: { primitive: string; children?: ChildAssignment[] },
    path: string,
    errors: ValidationError[],
    resolved: Record<string, string>,
  ): void {
    if (!this.primitives.has(instance.primitive)) {
      errors.push({
        code: 'UNKNOWN_PRIMITIVE',
        path,
        message: `Primitive "${instance.primitive}" is not registered`,
        primitive: instance.primitive,
      });
      return;
    }

    const def = this.primitives.get(instance.primitive)!;
    resolved[instance.primitive] = def.version;

    if (instance.children) {
      for (let i = 0; i < instance.children.length; i++) {
        this.resolvePrimitive(instance.children[i], `${path}.children[${i}]`, errors, resolved);
      }
    }
  }

  private checkConstraints(
    instance: { primitive: string; children?: ChildAssignment[] },
    parentId: string | undefined,
    path: string,
    errors: ValidationError[],
    counts: Map<string, number>,
    tree: CompositionTree,
  ): void {
    const def = this.primitives.get(instance.primitive);
    if (!def) return;

    // Check allowed_in
    if (parentId && def.constraints?.allowed_in) {
      const matches = def.constraints.allowed_in.some(pattern => {
        if (pattern === '*') return true;
        if (pattern.includes('*')) {
          const regex = new RegExp('^' + pattern.replace(/\*/g, '.*') + '$');
          return regex.test(parentId);
        }
        return pattern === parentId;
      });

      if (!matches) {
        errors.push({
          code: 'CONSTRAINT_VIOLATION',
          path,
          message: `Primitive "${instance.primitive}" is not allowed inside "${parentId}"`,
          primitive: instance.primitive,
          constraint: 'allowed_in',
          suggestion: `Place "${instance.primitive}" inside one of: ${def.constraints.allowed_in.join(', ')}`,
        });
      }
    }

    // Check max_instances
    if (def.constraints?.max_instances) {
      const count = counts.get(instance.primitive) || 0;
      if (count > def.constraints.max_instances) {
        errors.push({
          code: 'MAX_INSTANCES_EXCEEDED',
          path,
          message: `Primitive "${instance.primitive}" has ${count} instances but max is ${def.constraints.max_instances}`,
          primitive: instance.primitive,
          constraint: 'max_instances',
        });
      }
    }

    // Check conflicts
    if (def.constraints?.conflicts_with) {
      for (const conflict of def.constraints.conflicts_with) {
        if ((counts.get(conflict) || 0) > 0) {
          errors.push({
            code: 'CONFLICT',
            path: '$',
            message: `Primitive "${instance.primitive}" conflicts with "${conflict}"`,
            primitive: instance.primitive,
            constraint: 'conflicts_with',
          });
        }
      }
    }

    // Check can_contain for parent
    if (def.constraints?.can_contain && instance.children) {
      for (let i = 0; i < instance.children.length; i++) {
        const child = instance.children[i];
        const matches = def.constraints.can_contain.some(pattern => {
          if (pattern === '*') return true;
          if (pattern.includes('*')) {
            const regex = new RegExp('^' + pattern.replace(/\*/g, '.*') + '$');
            return regex.test(child.primitive);
          }
          return pattern === child.primitive;
        });

        if (!matches) {
          errors.push({
            code: 'CONSTRAINT_VIOLATION',
            path: `${path}.children[${i}]`,
            message: `Primitive "${instance.primitive}" cannot contain "${child.primitive}"`,
            primitive: instance.primitive,
            constraint: 'can_contain',
          });
        }
      }
    }

    // Check min/max children
    const childCount = instance.children?.length || 0;
    if (def.constraints?.min_children && childCount < def.constraints.min_children) {
      errors.push({
        code: 'CONSTRAINT_VIOLATION',
        path,
        message: `Primitive "${instance.primitive}" requires at least ${def.constraints.min_children} children but has ${childCount}`,
        primitive: instance.primitive,
        constraint: 'min_children',
      });
    }
    if (def.constraints?.max_children && childCount > def.constraints.max_children) {
      errors.push({
        code: 'CONSTRAINT_VIOLATION',
        path,
        message: `Primitive "${instance.primitive}" allows at most ${def.constraints.max_children} children but has ${childCount}`,
        primitive: instance.primitive,
        constraint: 'max_children',
      });
    }

    // Recurse
    if (instance.children) {
      for (let i = 0; i < instance.children.length; i++) {
        this.checkConstraints(
          instance.children[i],
          instance.primitive,
          `${path}.children[${i}]`,
          errors,
          counts,
          tree,
        );
      }
    }
  }

  private checkDataPipes(tree: CompositionTree, errors: ValidationError[]): void {
    if (!tree.data_pipes) return;

    const instanceIds = new Map<string, string>();
    this.collectInstanceIds(tree.root, instanceIds);

    for (let i = 0; i < tree.data_pipes.length; i++) {
      const pipe = tree.data_pipes[i];
      const pipePath = `$.data_pipes[${i}]`;

      if (!instanceIds.has(pipe.from.instance_id)) {
        errors.push({
          code: 'INVALID_PIPE',
          path: `${pipePath}.from`,
          message: `Instance "${pipe.from.instance_id}" not found in composition`,
        });
      }

      if (!instanceIds.has(pipe.to.instance_id)) {
        errors.push({
          code: 'INVALID_PIPE',
          path: `${pipePath}.to`,
          message: `Instance "${pipe.to.instance_id}" not found in composition`,
        });
      }
    }
  }

  private countInstances(instance: { primitive: string; children?: ChildAssignment[] }): Map<string, number> {
    const counts = new Map<string, number>();
    this.doCount(instance, counts);
    return counts;
  }

  private doCount(instance: { primitive: string; children?: ChildAssignment[] }, counts: Map<string, number>): void {
    counts.set(instance.primitive, (counts.get(instance.primitive) || 0) + 1);
    if (instance.children) {
      for (const child of instance.children) {
        this.doCount(child, counts);
      }
    }
  }

  private collectInstanceIds(
    instance: { primitive: string; instance_id?: string; children?: ChildAssignment[] },
    ids: Map<string, string>,
  ): void {
    if (instance.instance_id) {
      ids.set(instance.instance_id, instance.primitive);
    }
    if (instance.children) {
      for (const child of instance.children) {
        this.collectInstanceIds(child, ids);
      }
    }
  }
}

/**
 * Create a validator with registered primitives
 */
export function createValidator(options: {
  primitives: PrimitiveDefinition[];
}): Validator {
  return new Validator(options.primitives);
}
