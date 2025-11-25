CREATE TABLE teams (
        name VARCHAR(255) UNIQUE NOT NULL
);

CREATE TABLE users (
        id VARCHAR(255) PRIMARY KEY,
        username VARCHAR(255) NOT NULL,
        is_active BOOLEAN NOT NULL DEFAULT true,
        team_name VARCHAR(255) REFERENCES teams(name) ON DELETE SET NULL
);

CREATE TABLE pull_requests (
        id VARCHAR(255) PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        author_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
        is_merged BOOLEAN NOT NULL DEFAULT false,
        created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
        merged_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE pull_request_reviewers (
        pr_id VARCHAR(255) REFERENCES pull_requests(id) ON DELETE CASCADE,
        user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
        PRIMARY KEY (pr_id, user_id)
);
