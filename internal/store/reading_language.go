package store

const ReadingLanguageSchema = `
CREATE TABLE user_book_reading_languages (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    language TEXT NOT NULL,
    PRIMARY KEY (user_id, book_id)
);
CREATE INDEX reading_languages_book ON user_book_reading_languages(book_id);
`
