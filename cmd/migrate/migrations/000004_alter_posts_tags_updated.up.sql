ALTER TABLE posts
ADD COLUMN tags varchar(255)[] NOT NULL DEFAULT '{}';

ALTER TABLE posts
ADD COLUMN updated_at timestamp(0) with time zone NOT NULL DEFAULT now();