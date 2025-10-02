CREATE TABLE tasks (
                       id SERIAL PRIMARY KEY,
                       title VARCHAR(100) NOT NULL,
                       description TEXT,
                       local_date TIMESTAMP NOT NULL,
                       status INT DEFAULT 0,
                       user_id INT NOT NULL,
                       created_at TIMESTAMP,
                       updated_at TIMESTAMP
);
