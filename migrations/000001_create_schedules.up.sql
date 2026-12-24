CREATE TABLE schedules(
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    user_id TEXT NOT NULL,
    medication_name TEXT NOT NULL,
    frequency SMALLINT NOT NULL CHECK(frequency > 0) CHECK(frequency < 16),
    duration_days INTEGER CHECK(duration_days > 0),
    start_date DATE NOT NULL DEFAULT CURRENT_DATE
);