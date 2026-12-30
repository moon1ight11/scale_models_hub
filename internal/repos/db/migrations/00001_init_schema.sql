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
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        name VARCHAR(100) NOT NULL,
        slug VARCHAR(100) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE UNIQUE INDEX uq_categories_slug ON categories (slug);

CREATE TABLE
    subcategories (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        category_id UUID NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
        name VARCHAR(100) NOT NULL,
        slug VARCHAR(100) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE UNIQUE INDEX uq_subcategories_slug ON subcategories (slug);

CREATE INDEX idx_subcategories_category_id ON subcategories (category_id);

CREATE TABLE
    parameter_defs (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        subcategory_id UUID NOT NULL REFERENCES subcategories (id) ON DELETE CASCADE,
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
    manufacturers (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        category_id UUID NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
        name VARCHAR(100) NOT NULL,
        country VARCHAR(100) NULL
    );

CREATE INDEX idx_manufacturers_category_id ON manufacturers (category_id);

CREATE UNIQUE INDEX uq_manufacturers_category_name ON manufacturers (category_id, name);

CREATE TABLE
    marques (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        category_id UUID NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
        name VARCHAR(100) NOT NULL
    );

CREATE INDEX idx_marques_category_id ON marques (category_id);

CREATE UNIQUE INDEX uq_marques_category_name ON marques (category_id, name);

CREATE TABLE
    scales (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        value VARCHAR(20) NOT NULL,
        ratio INT NOT NULL DEFAULT 0,
        color VARCHAR(7) NOT NULL DEFAULT '#64748b'
    );

CREATE UNIQUE INDEX uq_scales_value ON scales (value);

CREATE TABLE
    models (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        category_id UUID NOT NULL REFERENCES categories (id),
        subcategory_id UUID NOT NULL REFERENCES subcategories (id),
        manufacturer_id UUID NOT NULL REFERENCES manufacturers (id),
        marque_id UUID NULL REFERENCES marques (id),
        scale_id UUID NOT NULL REFERENCES scales (id),
        name VARCHAR(200) NOT NULL,
        description TEXT NULL,
        parameters JSONB NOT NULL DEFAULT '{}'::jsonb,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX idx_models_user_id ON models (user_id);

CREATE INDEX idx_models_category_id ON models (category_id);

CREATE INDEX idx_models_subcategory_id ON models (subcategory_id);

CREATE INDEX idx_models_manufacturer_id ON models (manufacturer_id);

CREATE INDEX idx_models_marque_id ON models (marque_id);

CREATE INDEX idx_models_scale_id ON models (scale_id);

CREATE INDEX idx_models_created_at ON models (created_at);

CREATE INDEX idx_models_name ON models (name);

CREATE INDEX idx_models_parameters_gin ON models USING GIN (parameters jsonb_path_ops);

CREATE TRIGGER models_updated_at BEFORE
UPDATE ON models FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE TABLE
    model_images (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
        model_id UUID NOT NULL REFERENCES models (id) ON DELETE CASCADE,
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

DROP TABLE IF EXISTS marques;

DROP TABLE IF EXISTS manufacturers;

DROP TABLE IF EXISTS parameter_defs;

DROP TABLE IF EXISTS subcategories;

DROP TABLE IF EXISTS categories;

DROP TABLE IF EXISTS users;

DROP FUNCTION IF EXISTS set_updated_at ();

-- +goose StatementEnd
