CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    email      TEXT UNIQUE NOT NULL,
    gender     TEXT NOT NULL,
    birth_date DATE NOT NULL,
    deleted_at TIMESTAMPTZ DEFAULT NULL
);

CREATE TABLE IF NOT EXISTS user_friends (
    user_id   INTEGER REFERENCES users(id) ON DELETE CASCADE,
    friend_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, friend_id),
    CHECK (user_id <> friend_id)
);

INSERT INTO users (id, name, email, gender, birth_date, deleted_at) VALUES
(1, 'alex taylor', 'alex.taylor@example.com', 'male', '1991-01-14', NULL),
(2, 'emma stone', 'emma.stone@example.com', 'female', '1992-02-21', NULL),
(3, 'liam carter', 'liam.carter@example.com', 'male', '1990-03-08', NULL),
(4, 'olivia reed', 'olivia.reed@example.com', 'female', '1993-04-17', NULL),
(5, 'noah brooks', 'noah.brooks@example.com', 'male', '1989-05-30', NULL),
(6, 'ava bennett', 'ava.bennett@example.com', 'female', '1994-06-12', NULL),
(7, 'ethan clark', 'ethan.clark@example.com', 'male', '1991-07-23', NULL),
(8, 'mia parker', 'mia.parker@example.com', 'female', '1995-08-09', NULL),
(9, 'lucas evans', 'lucas.evans@example.com', 'male', '1990-09-15', NULL),
(10, 'sophia ross', 'sophia.ross@example.com', 'female', '1992-10-27', NULL),
(11, 'logan price', 'logan.price@example.com', 'male', '1988-11-03', NULL),
(12, 'isabella hayes', 'isabella.hayes@example.com', 'female', '1993-12-19', NULL),
(13, 'james ford', 'james.ford@example.com', 'male', '1991-01-31', NULL),
(14, 'charlotte cole', 'charlotte.cole@example.com', 'female', '1994-02-11', NULL),
(15, 'benjamin ward', 'benjamin.ward@example.com', 'male', '1989-03-25', NULL),
(16, 'amelia cruz', 'amelia.cruz@example.com', 'female', '1990-04-06', NULL),
(17, 'henry bell', 'henry.bell@example.com', 'male', '1992-05-18', NULL),
(18, 'harper king', 'harper.king@example.com', 'female', '1993-06-29', NULL),
(19, 'daniel scott', 'daniel.scott@example.com', 'male', '1987-07-13', NULL),
(20, 'evelyn cook', 'evelyn.cook@example.com', 'female', '1995-08-24', NULL),
(21, 'matthew gray', 'matthew.gray@example.com', 'male', '1991-09-02', NULL),
(22, 'ella murphy', 'ella.murphy@example.com', 'female', '1994-10-16', NULL),
(23, 'jack cooper', 'jack.cooper@example.com', 'male', '1990-11-28', NULL),
(24, 'scarlett bailey', 'scarlett.bailey@example.com', 'female', '1992-12-07', NULL),
(25, 'owen rivera', 'owen.rivera@example.com', 'male', '1988-01-20', NULL)
ON CONFLICT (id) DO NOTHING;

SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));

INSERT INTO user_friends (user_id, friend_id) VALUES
(1,3),(3,1),
(1,4),(4,1),
(1,5),(5,1),
(1,6),(6,1),
(2,3),(3,2),
(2,4),(4,2),
(2,5),(5,2),
(2,7),(7,2),
(6,8),(8,6),
(6,9),(9,6),
(6,10),(10,6),
(6,11),(11,6),
(7,8),(8,7),
(7,9),(9,7),
(7,10),(10,7),
(7,12),(12,7),
(3,13),(13,3),
(3,14),(14,3),
(4,13),(13,4),
(4,15),(15,4),
(5,14),(14,5),
(5,15),(15,5),
(8,16),(16,8),
(9,16),(16,9),
(10,16),(16,10),
(11,17),(17,11),
(12,17),(17,12),
(13,18),(18,13),
(14,18),(18,14),
(15,18),(18,15),
(19,20),(20,19),
(20,21),(21,20),
(21,22),(22,21),
(22,23),(23,22),
(23,24),(24,23),
(24,25),(25,24)
ON CONFLICT (user_id, friend_id) DO NOTHING;
