DROP INDEX IF EXISTS products_name_trgm_idx;
DROP INDEX IF EXISTS products_search_vector_idx;
ALTER TABLE products DROP COLUMN IF EXISTS search_vector;
DROP FUNCTION IF EXISTS immutable_unaccent(text);
DROP INDEX IF EXISTS products_normalized_specs_idx;
ALTER TABLE products DROP COLUMN IF EXISTS normalized_specs;
