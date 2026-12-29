-- +goose Up
-- +goose StatementBegin
INSERT INTO
    scales (value)
VALUES
    ('1:8'),
    ('1:12'),
    ('1:18'),
    ('1:24'),
    ('1:32'),
    ('1:43'),
    ('1:64'),
    ('1:72'),
    ('1:87'),
    ('1:100'),
    ('1:144'),
    ('1:200'),
    ('1:350'),
    ('1:700'),
    ('1:1000');

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM scales
WHERE
    value IN (
        '1:8',
        '1:12',
        '1:18',
        '1:24',
        '1:32',
        '1:43',
        '1:64',
        '1:72',
        '1:87',
        '1:100',
        '1:144',
        '1:200',
        '1:350',
        '1:700',
        '1:1000'
    );

-- +goose StatementEnd