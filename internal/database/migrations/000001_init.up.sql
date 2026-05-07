DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'jenis_interaksi') THEN
        CREATE TYPE jenis_interaksi AS ENUM ('view', 'ngakak', 'receh', 'apasih', 'share');
    END IF;
END $$;


CREATE TABLE IF NOT EXISTS admin (
    id_admin SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS category (
    id_kategori VARCHAR(100) PRIMARY KEY,
    nama_kategori VARCHAR(100) NOT NULL,
    emote VARCHAR(100) NOT NULL,
    description VARCHAR(255) NOT NULL,
    color VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS joke (
    id_joke SERIAL PRIMARY KEY,
    id_kategori VARCHAR(100) NOT NULL REFERENCES category(id_kategori) ON DELETE CASCADE,
    konten_joke TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS joke_interaction (
    id_interaction SERIAL PRIMARY KEY,
    id_joke INT NOT NULL REFERENCES joke(id_joke) ON DELETE CASCADE,
    guest_id VARCHAR(100) NOT NULL,
    jenis_interaksi jenis_interaksi NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (guest_id, id_joke, jenis_interaksi)
);

CREATE TABLE IF NOT EXISTS joke_stats_daily (
    id SERIAL PRIMARY KEY,
    id_joke INT NOT NULL REFERENCES joke(id_joke) ON DELETE CASCADE,
    tanggal DATE NOT NULL,
    total_view INT DEFAULT 0,
    total_reaction INT DEFAULT 0,
    total_share INT DEFAULT 0,
    score FLOAT DEFAULT 0,
    UNIQUE (id_joke, tanggal)
);
