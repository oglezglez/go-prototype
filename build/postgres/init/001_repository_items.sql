CREATE TABLE IF NOT EXISTS repository_items (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL
);

INSERT INTO repository_items (id, title)
VALUES
  ('1', 'First postgres item'),
  ('2', 'Second postgres item')
ON CONFLICT (id) DO UPDATE
SET title = EXCLUDED.title;

