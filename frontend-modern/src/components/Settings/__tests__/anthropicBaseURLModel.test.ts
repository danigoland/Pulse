import { describe, expect, it } from 'vitest';
import { getAIProviderConfig } from '../aiSettingsModel';

describe('Anthropic provider base URL configuration', () => {
  it('exposes an editable Anthropic-compatible base URL field', () => {
    // When
    const config = getAIProviderConfig('anthropic');

    // Then
    expect(config.extraFields?.map((field) => field.inputField)).toContain('anthropicBaseUrl');
  });
});
