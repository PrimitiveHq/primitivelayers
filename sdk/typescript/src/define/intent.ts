import { IntentDeclaration, IntentExample } from '../core/types';

/**
 * Factory for creating intent declarations
 */
export const Intent = {
  create(options: {
    primary: string;
    description?: string;
    categories?: string[];
    capabilities?: string[];
    examples?: IntentExample[];
  }): IntentDeclaration {
    return {
      primary: options.primary,
      description: options.description,
      categories: options.categories,
      capabilities: options.capabilities,
      examples: options.examples,
    };
  },
};
