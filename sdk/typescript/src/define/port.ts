import { Port } from '../core/types';
import { SchemaNode } from './schema';

/**
 * Factory for creating port definitions
 */
export const PortFactory = {
  input(name: string, typeSchema: SchemaNode): PortBuilder {
    return new PortBuilder(name, typeSchema, 'input');
  },

  output(name: string, typeSchema: SchemaNode): PortBuilder {
    return new PortBuilder(name, typeSchema, 'output');
  },
};

class PortBuilder {
  private _name: string;
  private _typeSchema: SchemaNode;
  private _direction: 'input' | 'output';
  private _required = false;
  private _description?: string;

  constructor(name: string, typeSchema: SchemaNode, direction: 'input' | 'output') {
    this._name = name;
    this._typeSchema = typeSchema;
    this._direction = direction;
  }

  required(): PortBuilder {
    this._required = true;
    return this;
  }

  optional(): PortBuilder {
    this._required = false;
    return this;
  }

  describe(desc: string): PortBuilder {
    this._description = desc;
    return this;
  }

  build(): Port {
    return {
      name: this._name,
      type_schema: this._typeSchema.toJSON(),
      required: this._required,
      description: this._description,
    };
  }
}
