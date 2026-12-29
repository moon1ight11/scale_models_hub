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

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM subcategories
WHERE
    slug IN ('legkovye', 'sportkary', 'srednie');

-- +goose StatementEnd