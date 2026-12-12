CREATE TABLE If Not Exists sessions (
	token TEXT PRIMARY KEY,
	data BLOB NOT NULL,
	expiry REAL NOT NULL
);

CREATE INDEX If Not Exists sessions_expiry_idx ON sessions(expiry);
