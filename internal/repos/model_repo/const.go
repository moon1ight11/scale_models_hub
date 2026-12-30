package model_repo

const baseSelect = `
SELECT
    m.id, m.user_id, m.category_id, m.subcategory_id, m.manufacturer_id, m.marque_id, m.scale_id,
    m.name, m.description, m.parameters, m.created_at, m.updated_at,
    c.id, c.name, c.slug,
    s.id, s.name, s.slug,
    mf.id, mf.name, mf.country,
    mq.id, mq.name,
    sc.id, sc.value, sc.ratio, sc.color,
    u.id, u.username, u.city
FROM models m
JOIN categories    c  ON c.id  = m.category_id
JOIN subcategories s  ON s.id  = m.subcategory_id
JOIN manufacturers mf ON mf.id = m.manufacturer_id
LEFT JOIN marques  mq ON mq.id = m.marque_id
JOIN scales        sc ON sc.id = m.scale_id
JOIN users         u  ON u.id  = m.user_id
`

const (
	SortCreatedAtDesc = "created_at_desc"
	SortCreatedAtAsc  = "created_at_asc"
	SortNameAsc       = "name_asc"
	SortNameDesc      = "name_desc"
	SortUpdatedAtDesc = "updated_at_desc"
	SortUpdatedAtAsc  = "updated_at_asc"
)
