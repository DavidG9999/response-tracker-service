DROP TABLE IF EXISTS tasks;

CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO tasks (title, description, completed) 
VALUES ('Повторяем гошечку', 'Пройти курс', 'false'),
       ('Написать REAT API', 'Посмотреть видео и написать самому', 'false'),
       ('Релиз', 'Поднять приложение', 'false');