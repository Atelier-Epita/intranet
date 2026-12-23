import { describe, expect, it } from 'vitest';
import { categoryFieldErrors, categoryInput, categoryValues, MAX_ATTRIBUTES } from './categoryForm';
import { keyFromLabel } from './optionForm';

describe('keyFromLabel', () => {
  it('derives a snake_case key', () => {
    expect(keyFromLabel('Taille du motif')).toBe('taille_du_motif');
    expect(keyFromLabel('Côté (cm)')).toBe('cote_cm');
    expect(keyFromLabel('3D Modèle')).toBe('d_modele');
    expect(keyFromLabel('')).toBe('');
  });
});

describe('categoryInput', () => {
  it('round-trips a category with an enum attribute', () => {
    const v = categoryValues({
      id: 'C1',
      version: 1,
      position: 0,
      name: 'Textile',
      description: '',
      parent_id: '',
      attributes: [
        { key: 'size', label: 'Taille', type: 'enum', required: true, options: ['S', 'M'] },
      ],
      option_groups: [],
      fields: [],
      defaults: {},
      created_by: 'kc-1',
      created_at: '',
      updated_at: '',
    });
    expect(v.attributes[0]?.options).toBe('S\nM');
    v.attributes[0] = { ...(v.attributes[0] as (typeof v.attributes)[0]), options: 'S, M\nL\nS' };
    expect(categoryInput(v).input).toEqual({
      name: 'Textile',
      description: '',
      parent_id: '',
      attributes: [
        { key: 'size', label: 'Taille', type: 'enum', required: true, options: ['S', 'M', 'L'] },
      ],
      option_groups: [],
      fields: [],
      defaults: { kind: '', unit: '', vat_rate_bp: null, sourcing: '', tasks: [] },
    });
  });

  it('reports invalid rows', () => {
    const v = categoryValues();
    v.attributes = [
      { key: 'Bad', label: '', type: 'text', required: false, options: '' },
      { key: 'color', label: 'Couleur', type: 'enum', required: false, options: ' ' },
      { key: 'color', label: 'Teinte', type: 'text', required: false, options: '' },
      { key: '', label: 'Vide', type: 'number', required: false, options: '' },
    ];
    const { input, errors } = categoryInput(v);
    expect(input).toBeUndefined();
    expect(errors).toEqual({
      name: 'required',
      'attributes[0].key': 'attribute_key',
      'attributes[0].label': 'required',
      'attributes[1].options': 'required',
      'attributes[2].key': 'duplicate',
      'attributes[3].key': 'required',
    });
    const many = categoryValues();
    many.name = 'X';
    many.attributes = Array.from({ length: MAX_ATTRIBUTES + 1 }, (_, i) => ({
      key: `k${i}`,
      label: 'L',
      type: 'text' as const,
      required: false,
      options: '',
    }));
    expect(categoryInput(many).errors.attributes).toBe('max');
  });

  it('maps the key format code', () => {
    expect(categoryFieldErrors({ 'attributes[0].key': 'format', name: 'format' })).toEqual({
      'attributes[0].key': 'attribute_key',
      name: 'format',
    });
  });
});
