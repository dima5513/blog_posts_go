-- +goose Up
-- +goose StatementBegin
CREATE TABLE posts (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       content TEXT NOT NULL,
                       author_id UUID NOT NULL,
                       created_at TIMESTAMPTZ DEFAULT NOW(),
                       updated_at TIMESTAMPTZ DEFAULT NOW(),

                       FOREIGN KEY (author_id) REFERENCES users(id)
);



CREATE OR REPLACE TRIGGER set_updated_at_value
    BEFORE UPDATE ON posts
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS set_updated_at_value ON posts;
DROP TABLE IF EXISTS posts;
-- +goose StatementEnd
