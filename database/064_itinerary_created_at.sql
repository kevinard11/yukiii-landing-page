-- Tanggal pembuatan itinerary lama tidak diketahui. Default hanya berlaku untuk baris baru.
ALTER TABLE itineraries ADD COLUMN created_at timestamptz;
ALTER TABLE itineraries ALTER COLUMN created_at SET DEFAULT CURRENT_TIMESTAMP;
