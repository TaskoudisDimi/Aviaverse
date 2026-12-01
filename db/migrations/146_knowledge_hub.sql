-- Public "Knowledge Hub" content — standalone articles (not tied to an
-- EASA module/subject) the client writes and organizes into 4 fixed
-- categories. Visible to everyone, logged in or not, same as About/Literature.
CREATE TABLE IF NOT EXISTS knowledge_hub_posts (
    id          SERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    category    TEXT NOT NULL CHECK (category IN (
                    'engineering_fundamentals',
                    'aircraft_systems',
                    'maintenance_insights',
                    'technical_articles'
                )),
    content     TEXT NOT NULL,
    published   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS knowledge_hub_posts_category_idx ON knowledge_hub_posts(category);
