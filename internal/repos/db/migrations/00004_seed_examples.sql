-- +goose Up
-- +goose StatementBegin
INSERT INTO
    subcategories (category_id, name, slug)
SELECT
    id,
    'Легковые',
    'legkovye'
FROM
    categories
WHERE
    slug = 'avtomobili';

INSERT INTO
    parameter_defs (
        subcategory_id,
        name,
        type,
        options,
        unit,
        is_filterable,
        is_required,
        sort_order
    )
SELECT
    s.id,
    'Год выпуска',
    'number',
    NULL,
    'год',
    TRUE,
    TRUE,
    1
FROM
    subcategories s
WHERE
    s.slug = 'legkovye';

INSERT INTO
    manufacturers (category_id, name, country)
SELECT
    c.id,
    m.name,
    m.country
FROM
    categories c
    JOIN (
        VALUES
            ('Tamiya', 'Япония'),
            ('Revell', 'Германия'),
            ('Hasegawa', 'Япония')
    ) AS m (name, country) ON TRUE
WHERE
    c.slug = 'avtomobili';

INSERT INTO
    marques (category_id, name)
SELECT
    c.id,
    m.name
FROM
    categories c
    JOIN (
        VALUES
            ('BMW'),
            ('Mercedes-Benz'),
            ('Audi'),
            ('Ferrari')
    ) AS m (name) ON TRUE
WHERE
    c.slug = 'avtomobili';

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM marques
WHERE
    name IN ('BMW', 'Mercedes-Benz', 'Audi', 'Ferrari');

DELETE FROM manufacturers
WHERE
    name IN ('Tamiya', 'Revell', 'Hasegawa');

DELETE FROM subcategories
WHERE
    slug IN ('legkovye', 'sportkary', 'srednie');

-- +goose StatementEnd
