-- Platform DB is created via POSTGRES_DB (gowa_platform).
-- WhatsApp session store uses a separate database.
CREATE DATABASE gowa_whatsapp;
-- Chat message history mirror (optional Postgres; default is SQLite file in storages/)
CREATE DATABASE gowa_chatstorage;
