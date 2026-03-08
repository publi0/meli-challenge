DROP TABLE IF EXISTS items;

CREATE TABLE IF NOT EXISTS items (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    price REAL NOT NULL,
    category TEXT NOT NULL,
    image TEXT NOT NULL,
    url TEXT NOT NULL,
    description TEXT NOT NULL,
    rating REAL NOT NULL CHECK (rating >= 0 AND rating <= 5),
    specs TEXT NOT NULL CHECK (json_valid(specs))
);
