-- name: get-current-epoch
-- Get current active epoch (for epoch_id reference only)
SELECT 
    id as epoch_id,
    epoch_number,
    start_time
FROM epochs
WHERE end_time IS NULL
LIMIT 1;

-- name: upsert-validator
-- Upsert a validator (updates URL and name on conflict)
-- $1: address TEXT
-- $2: name TEXT
-- $3: url TEXT
INSERT INTO validators (address, name, url)
VALUES ($1, $2, $3)
ON CONFLICT (address) DO UPDATE SET
    name = EXCLUDED.name,
    url = EXCLUDED.url;

-- name: get-all-validators
-- Get all validators in the system
SELECT id, address, name, url
FROM validators
ORDER BY id ASC;

-- name: insert-epoch-tracker
-- Insert or update internal epoch tracker entry
-- $1: epoch_number
INSERT INTO internal_epoch_tracker (epoch_number, last_rpc_collection_at)
VALUES ($1, CURRENT_TIMESTAMP)
ON CONFLICT (epoch_number) DO UPDATE SET last_rpc_collection_at = CURRENT_TIMESTAMP;

-- name: get-last-epoch-tracker
-- Get most recent epoch tracker entry
SELECT id, epoch_number, last_rpc_collection_at, created_at, updated_at
FROM internal_epoch_tracker
ORDER BY last_rpc_collection_at DESC
LIMIT 1;

-- name: get-epoch-tracker-by-number
-- Get epoch tracker entry by epoch number
-- $1: epoch_number
SELECT id, epoch_number, last_rpc_collection_at, created_at, updated_at
FROM internal_epoch_tracker
WHERE epoch_number = $1;

-- name: insert-downtime-event
-- Record downtime event when ping fails
-- $1: validator_id
-- $2: epoch_id
-- $3: reason
-- $4: extra_error_details
INSERT INTO downtime_events (validator_id, epoch_id, reason, extra_error_details)
VALUES ($1, $2, $3, $4);