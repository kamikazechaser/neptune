CREATE TABLE validators (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    address TEXT UNIQUE NOT NULL,
    name TEXT,
    url TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE epochs (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    epoch_number INTEGER UNIQUE NOT NULL,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE,
    duration_minutes INTEGER,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE validator_epochs (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    validator_id INTEGER NOT NULL REFERENCES validators(id) ON DELETE CASCADE,
    epoch_id INTEGER NOT NULL REFERENCES epochs(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(validator_id, epoch_id)
);

CREATE TABLE reason_types (
    value TEXT PRIMARY KEY
);

INSERT INTO reason_types (value) VALUES
    ('HTTP_ERROR_DOWN'),
    ('NETWORK_ERROR_DOWN'),
    ('LARGE_DELTA_DOWN'),
    ('INCORRECT_METADATA_DOWN');

CREATE TABLE downtime_events (
    id INT GENERATED ALWAYS AS IDENTITY,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    epoch_id INTEGER NOT NULL REFERENCES epochs(id) ON DELETE CASCADE,
    reason TEXT REFERENCES reason_types(value) NOT NULL,
    validator_id INT NOT NULL REFERENCES validators(id),
    extra_error_details TEXT,
    PRIMARY KEY (id, created_at)
)
WITH (
    timescaledb.hypertable,
    timescaledb.partition_column='created_at',
    timescaledb.segmentby='validator_id'
);
CREATE INDEX ON downtime_events (validator_id, created_at DESC);
CREATE INDEX ON downtime_events (reason, created_at DESC);

CREATE TABLE epoch_reports (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    validator_id INTEGER NOT NULL REFERENCES validators(id) ON DELETE CASCADE,
    epoch_id INTEGER NOT NULL REFERENCES epochs(id) ON DELETE CASCADE,
    duration_minutes INTEGER NOT NULL,
    downtime_minutes INTEGER NOT NULL,
    uptime_minutes INTEGER NOT NULL,  
    uptime_percentage DECIMAL(5,2) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(validator_id, epoch_id)
);

CREATE INDEX idx_validators_address ON validators(address);
CREATE INDEX idx_epochs_number ON epochs(epoch_number);
CREATE INDEX idx_epochs_current ON epochs(end_time) WHERE end_time IS NULL;
CREATE INDEX idx_epochs_time_range ON epochs(start_time, end_time);
CREATE INDEX idx_validator_epochs_epoch ON validator_epochs(epoch_id);
CREATE INDEX idx_validator_epochs_validator ON validator_epochs(validator_id);
CREATE INDEX idx_epoch_reports_epoch ON epoch_reports(epoch_id);
CREATE INDEX idx_epoch_reports_validator ON epoch_reports(validator_id);

create function update_timestamp()
    returns trigger
as $$
begin
    new.updated_at = current_timestamp;
    return new;
end;
$$ language plpgsql;

create trigger update_validators_timestamp
    before update on validators
for each row
execute procedure update_timestamp();

create trigger update_epochs_timestamp
    before update on epochs
for each row
execute procedure update_timestamp(); 