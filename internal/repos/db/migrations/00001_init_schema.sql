-- +goose Up
-- +goose StatementBegin
CREATE
OR REPLACE FUNCTION set_updated_at () RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE
    users (
        id BIGSERIAL PRIMARY KEY,
        username VARCHAR(50) NOT NULL,
        phone VARCHAR(20) NULL,
        city VARCHAR(100) NULL,
        password_hash TEXT NOT NULL,
        role VARCHAR(20) NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE UNIQUE INDEX uq_users_username_lower ON users (lower(username));

CREATE TRIGGER users_updated_at BEFORE
UPDATE ON users FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE TABLE
    categories (
        id BIGSERIAL PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        slug VARCHAR(100) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE UNIQUE INDEX uq_categories_slug ON categories (slug);

CREATE TABLE
    subcategories (
        id BIGSERIAL PRIMARY KEY,
        category_id BIGINT NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
        name VARCHAR(100) NOT NULL,
        slug VARCHAR(100) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE UNIQUE INDEX uq_subcategories_slug ON subcategories (slug);

CREATE INDEX idx_subcategories_category_id ON subcategories (category_id);

CREATE TABLE
    parameter_defs (
        id BIGSERIAL PRIMARY KEY,
        subcategory_id BIGINT NOT NULL REFERENCES subcategories (id) ON DELETE CASCADE,
        name VARCHAR(100) NOT NULL,
        type VARCHAR(20) NOT NULL CHECK (
            type IN ('string', 'number', 'enum', 'bool')
        ),
        options JSONB NULL,
        unit VARCHAR(50) NULL,
        is_filterable BOOLEAN NOT NULL DEFAULT TRUE,
        is_required BOOLEAN NOT NULL DEFAULT TRUE,
        sort_order INT NOT NULL DEFAULT 0
    );

CREATE INDEX idx_parameter_defs_subcategory_id ON parameter_defs (subcategory_id);

CREATE TABLE
    brands (
        id BIGSERIAL PRIMARY KEY,
        category_id BIGINT NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
        name VARCHAR(100) NOT NULL,
        country VARCHAR(100) NULL
    );

CREATE INDEX idx_brands_category_id ON brands (category_id);

CREATE UNIQUE INDEX uq_brands_category_name ON brands (category_id, name);

CREATE TABLE
    scales (id BIGSERIAL PRIMARY KEY, value VARCHAR(20) NOT NULL);

CREATE UNIQUE INDEX uq_scales_value ON scales (value);

CREATE TABLE
    models (
        id BIGSERIAL PRIMARY KEY,
        user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        category_id BIGINT NOT NULL REFERENCES categories (id),
        subcategory_id BIGINT NOT NULL REFERENCES subcategories (id),
        brand_id BIGINT NOT NULL REFERENCES brands (id),
        scale_id BIGINT NOT NULL REFERENCES scales (id),
        name VARCHAR(200) NOT NULL,
        description TEXT NULL,
        parameters JSONB NOT NULL DEFAULT '{}'::jsonb,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX idx_models_user_id ON models (user_id);

CREATE INDEX idx_models_category_id ON models (category_id);

CREATE INDEX idx_models_subcategory_id ON models (subcategory_id);

CREATE INDEX idx_models_brand_id ON models (brand_id);

CREATE INDEX idx_models_scale_id ON models (scale_id);

CREATE INDEX idx_models_created_at ON models (created_at);

CREATE INDEX idx_models_name ON models (name);

CREATE INDEX idx_models_parameters_gin ON models USING GIN (parameters jsonb_path_ops);

CREATE TRIGGER models_updated_at BEFORE
UPDATE ON models FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE TABLE
    model_images (
        id BIGSERIAL PRIMARY KEY,
        model_id BIGINT NOT NULL REFERENCES models (id) ON DELETE CASCADE,
        file_path TEXT NOT NULL,
        sort_order INT NOT NULL DEFAULT 0,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX idx_model_images_model_id ON model_images (model_id);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS model_images;

DROP TABLE IF EXISTS models;

DROP TABLE IF EXISTS scales;

DROP TABLE IF EXISTS brands;

DROP TABLE IF EXISTS parameter_defs;

DROP TABLE IF EXISTS subcategories;

DROP TABLE IF EXISTS categories;

DROP TABLE IF EXISTS users;

DROP FUNCTION IF EXISTS set_updated_at ();

-- +goose StatementEnd