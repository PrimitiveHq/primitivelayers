/**
 * Schema builder for defining primitive configuration schemas
 */

export interface SchemaNode {
  toJSON(): Record<string, unknown>;
}

class StringSchema implements SchemaNode {
  private _description?: string;
  private _required = false;
  private _enum?: string[];
  private _default?: string;
  private _maxLength?: number;
  private _pattern?: string;

  describe(desc: string): StringSchema {
    this._description = desc;
    return this;
  }

  required(): StringSchema {
    this._required = true;
    return this;
  }

  optional(): StringSchema {
    this._required = false;
    return this;
  }

  maxLength(n: number): StringSchema {
    this._maxLength = n;
    return this;
  }

  pattern(p: string): StringSchema {
    this._pattern = p;
    return this;
  }

  default(v: string): StringSchema {
    this._default = v;
    return this;
  }

  isRequired(): boolean {
    return this._required;
  }

  toJSON(): Record<string, unknown> {
    const schema: Record<string, unknown> = { type: 'string' };
    if (this._description) schema.description = this._description;
    if (this._enum) schema.enum = this._enum;
    if (this._default !== undefined) schema.default = this._default;
    if (this._maxLength) schema.maxLength = this._maxLength;
    if (this._pattern) schema.pattern = this._pattern;
    return schema;
  }
}

class NumberSchema implements SchemaNode {
  private _description?: string;
  private _required = false;
  private _minimum?: number;
  private _maximum?: number;
  private _default?: number;
  private _isInteger = false;

  describe(desc: string): NumberSchema {
    this._description = desc;
    return this;
  }

  required(): NumberSchema {
    this._required = true;
    return this;
  }

  optional(): NumberSchema {
    this._required = false;
    return this;
  }

  min(n: number): NumberSchema {
    this._minimum = n;
    return this;
  }

  max(n: number): NumberSchema {
    this._maximum = n;
    return this;
  }

  integer(): NumberSchema {
    this._isInteger = true;
    return this;
  }

  default(n: number): NumberSchema {
    this._default = n;
    return this;
  }

  isRequired(): boolean {
    return this._required;
  }

  toJSON(): Record<string, unknown> {
    const schema: Record<string, unknown> = { type: this._isInteger ? 'integer' : 'number' };
    if (this._description) schema.description = this._description;
    if (this._minimum !== undefined) schema.minimum = this._minimum;
    if (this._maximum !== undefined) schema.maximum = this._maximum;
    if (this._default !== undefined) schema.default = this._default;
    return schema;
  }
}

class BooleanSchema implements SchemaNode {
  private _description?: string;
  private _default?: boolean;
  private _required = false;

  describe(desc: string): BooleanSchema {
    this._description = desc;
    return this;
  }

  required(): BooleanSchema {
    this._required = true;
    return this;
  }

  default(v: boolean): BooleanSchema {
    this._default = v;
    return this;
  }

  isRequired(): boolean {
    return this._required;
  }

  toJSON(): Record<string, unknown> {
    const schema: Record<string, unknown> = { type: 'boolean' };
    if (this._description) schema.description = this._description;
    if (this._default !== undefined) schema.default = this._default;
    return schema;
  }
}

class EnumSchema implements SchemaNode {
  private _values: string[];
  private _description?: string;
  private _default?: string;
  private _required = false;

  constructor(values: string[]) {
    this._values = values;
  }

  describe(desc: string): EnumSchema {
    this._description = desc;
    return this;
  }

  required(): EnumSchema {
    this._required = true;
    return this;
  }

  default(v: string): EnumSchema {
    this._default = v;
    return this;
  }

  isRequired(): boolean {
    return this._required;
  }

  toJSON(): Record<string, unknown> {
    const schema: Record<string, unknown> = { type: 'string', enum: this._values };
    if (this._description) schema.description = this._description;
    if (this._default !== undefined) schema.default = this._default;
    return schema;
  }
}

class ObjectSchema implements SchemaNode {
  private _properties: Record<string, SchemaNode>;
  private _description?: string;
  private _required = false;

  constructor(properties: Record<string, SchemaNode>) {
    this._properties = properties;
  }

  describe(desc: string): ObjectSchema {
    this._description = desc;
    return this;
  }

  required(): ObjectSchema {
    this._required = true;
    return this;
  }

  optional(): ObjectSchema {
    this._required = false;
    return this;
  }

  isRequired(): boolean {
    return this._required;
  }

  toJSON(): Record<string, unknown> {
    const properties: Record<string, unknown> = {};
    const requiredFields: string[] = [];

    for (const [key, node] of Object.entries(this._properties)) {
      properties[key] = node.toJSON();
      if ('isRequired' in node && (node as { isRequired(): boolean }).isRequired()) {
        requiredFields.push(key);
      }
    }

    const schema: Record<string, unknown> = {
      type: 'object',
      properties,
    };

    if (requiredFields.length > 0) schema.required = requiredFields;
    if (this._description) schema.description = this._description;

    return schema;
  }
}

class ArraySchema implements SchemaNode {
  private _items: SchemaNode;
  private _description?: string;
  private _required = false;

  constructor(items: SchemaNode) {
    this._items = items;
  }

  describe(desc: string): ArraySchema {
    this._description = desc;
    return this;
  }

  required(): ArraySchema {
    this._required = true;
    return this;
  }

  optional(): ArraySchema {
    this._required = false;
    return this;
  }

  isRequired(): boolean {
    return this._required;
  }

  toJSON(): Record<string, unknown> {
    const schema: Record<string, unknown> = {
      type: 'array',
      items: this._items.toJSON(),
    };
    if (this._description) schema.description = this._description;
    return schema;
  }
}

/** Schema factory functions */
export const Schema = {
  string(): StringSchema {
    return new StringSchema();
  },

  number(): NumberSchema {
    return new NumberSchema();
  },

  integer(): NumberSchema {
    return new NumberSchema().integer();
  },

  boolean(): BooleanSchema {
    return new BooleanSchema();
  },

  enum(values: string[]): EnumSchema {
    return new EnumSchema(values);
  },

  object(properties: Record<string, SchemaNode>): ObjectSchema {
    return new ObjectSchema(properties);
  },

  array(items: SchemaNode): ArraySchema {
    return new ArraySchema(items);
  },

  dateTime(): StringSchema {
    return new StringSchema().pattern('^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}');
  },
};
