ALTER TABLE users ADD CONSTRAINT user_email_key UNIQUE (email);

ALTER TABLE users ADD CONSTRAINT user_username_key UNIQUE (username);
