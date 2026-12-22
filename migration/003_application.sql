
CREATE TABLE applications (
    application_id SERIAL PRIMARY KEY,
    job_id INT NOT NULL REFERENCES jobs(job_id),
    user_id INT NOT NULL,
    cover_letter TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(job_id, user_id)
);

ALTER TABLE jobs
ADD COLUMN freelancer_id INT;


ALTER TABLE applications
ADD CONSTRAINT unique_job_application
UNIQUE (job_id, user_id);



ALTER TABLE jobs
ADD CONSTRAINT valid_job_status
CHECK (status IN ('open', 'assigned', 'completed', 'cancelled'));

ALTER TABLE applications
ADD CONSTRAINT valid_application_status
CHECK (status IN ('pending', 'accepted', 'rejected'));


ALTER TABLE applications
ADD CONSTRAINT unique_job_application
UNIQUE (job_id, user_id);