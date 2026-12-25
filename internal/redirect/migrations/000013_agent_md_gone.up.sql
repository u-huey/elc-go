INSERT INTO urls AS u (path, status, note) VALUES
    ('/agent-md/dich-vu', 'gone', 'elc-temp#84'),
    ('/agent-md/du-an', 'gone', 'elc-temp#84'),
    ('/agent-md/form', 'gone', 'elc-temp#84'),
    ('/agent-md/gone', 'gone', 'elc-temp#84'),
    ('/agent-md/home', 'gone', 'elc-temp#84'),
    ('/agent-md/san-pham', 'gone', 'elc-temp#84'),
    ('/agent-md/thong-tin', 'gone', 'elc-temp#84'),
    ('/agent-md/tin-tuc', 'gone', 'elc-temp#84')
ON CONFLICT (path) DO UPDATE SET status = 'gone', note = EXCLUDED.note, changed_at = now()
WHERE u.status = 'undecided';
