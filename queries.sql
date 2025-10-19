-- name: get-current-epoch
-- Get current active epoch (returns NULL if none)
SELECT 
    id as epoch_id,
    epoch_number,
    start_time
FROM epochs
WHERE end_time IS NULL
LIMIT 1;

-- name: get-last-epoch-number
-- Get the latest epoch number to avoid duplicates
SELECT COALESCE(MAX(epoch_number), 0) as last_epoch_number
FROM epochs;

-- name: get-last-available-epoch-number
-- Get the last available (closed) epoch number
SELECT COALESCE(MAX(epoch_number), 0) as last_epoch_number
FROM epochs
WHERE end_time IS NOT NULL;

-- name: create-epoch
-- Create new epoch
-- $1: epoch_number
-- $2: start_time
INSERT INTO epochs (epoch_number, start_time)
VALUES ($1, $2)
RETURNING id as epoch_id;

-- name: upsert-validator
-- Upsert a validator
-- $1: address TEXT
-- $2: name TEXT
-- $3: url TEXT
INSERT INTO validators (address, name, url)
VALUES ($1, $2, $3)
ON CONFLICT (address) DO UPDATE SET
    name = EXCLUDED.name,
    url = EXCLUDED.url;

-- name: get-validator-ids
-- Get validator IDs for the elected set
-- $1: array of addresses
SELECT id, address 
FROM validators
WHERE address = ANY($1);

-- name: insert-validator-epoch
-- Insert elected validator for new epoch by address and epoch number
-- $1: validator_address
-- $2: epoch_number
INSERT INTO validator_epochs (validator_id, epoch_id)
SELECT v.id, e.id
FROM validators v
CROSS JOIN epochs e
WHERE v.address = $1 AND e.epoch_number = $2;

-- name: close-epoch
-- Close the current epoch by setting end_time to now
UPDATE epochs 
SET end_time = CURRENT_TIMESTAMP
WHERE end_time IS NULL;

-- name: get-closed-epoch-info
-- Get the closed epoch info for stats calculation
-- $1: epoch_number
SELECT 
    id as epoch_id,
    start_time,
    end_time,
    ROUND(EXTRACT(EPOCH FROM (end_time - start_time)) / 60) as duration_minutes
FROM epochs
WHERE epoch_number = $1;

-- name: update-epoch-duration
-- Update epoch duration
-- $1: duration_minutes
-- $2: epoch_id
UPDATE epochs 
SET duration_minutes = $1
WHERE id = $2;

-- name: insert-epoch-stats
-- Calculate and store epoch statistics
-- $1: epoch_id
-- $2: duration_minutes
INSERT INTO epoch_reports (
    validator_id,
    epoch_id,
    duration_minutes,
    downtime_minutes,
    uptime_minutes,
    uptime_percentage
)
SELECT 
    ve.validator_id,
    $1 as epoch_id,
    $2::INTEGER as duration_minutes,
    LEAST(COALESCE(COUNT(de.id), 0)::INTEGER, $2::INTEGER) as downtime_minutes,
    GREATEST(0, $2::INTEGER - COALESCE(COUNT(de.id), 0)::INTEGER) as uptime_minutes,
    ROUND((GREATEST(0, $2::INTEGER - COALESCE(COUNT(de.id), 0)::INTEGER)::DECIMAL / NULLIF($2::INTEGER, 0) * 100), 2) as uptime_percentage
FROM validator_epochs ve
LEFT JOIN downtime_events de ON 
    de.validator_id = ve.validator_id 
    AND de.epoch_id = $1
WHERE ve.epoch_id = $1
GROUP BY ve.validator_id
ON CONFLICT (validator_id, epoch_id) DO UPDATE SET
    duration_minutes = EXCLUDED.duration_minutes,
    downtime_minutes = EXCLUDED.downtime_minutes,
    uptime_minutes = EXCLUDED.uptime_minutes,
    uptime_percentage = EXCLUDED.uptime_percentage;

-- name: get-current-epoch-validators
-- Get current epoch and elected validator set
SELECT 
    v.id as validator_id,
    v.address,
    v.name,
    v.url,
    e.id as epoch_id,
    e.epoch_number,
    e.start_time
FROM epochs e
JOIN validator_epochs ve ON ve.epoch_id = e.id
JOIN validators v ON v.id = ve.validator_id
WHERE e.end_time IS NULL
ORDER BY v.id ASC;

-- name: insert-downtime-event
-- Record downtime event when ping fails
-- $1: validator_id
-- $2: epoch_id
-- $3: reason
-- $4: extra_error_details
INSERT INTO downtime_events (validator_id, epoch_id, reason, extra_error_details)
VALUES ($1, $2, $3, $4);

-- name: get-epoch-report
-- Get epoch report for specific epoch
-- $1: epoch_number
SELECT 
    v.address,
    v.name,
    v.url,
    er.duration_minutes,
    er.downtime_minutes,
    er.uptime_minutes,
    er.uptime_percentage,
    e.epoch_number,
    e.start_time,
    e.end_time
FROM epoch_reports er
JOIN validators v ON v.id = er.validator_id
JOIN epochs e ON e.id = er.epoch_id
WHERE e.epoch_number = $1
ORDER BY er.uptime_percentage DESC;

-- name: get-weekly-report
-- Get weekly aggregated report
-- $1: start epoch_number
-- $2: end epoch_number
SELECT 
    v.address,
    v.name,
    COUNT(er.epoch_id) as epochs_elected,
    SUM(er.duration_minutes) as total_duration_minutes,
    SUM(er.downtime_minutes) as total_downtime_minutes,
    SUM(er.uptime_minutes) as total_uptime_minutes,
    ROUND((SUM(er.uptime_minutes)::DECIMAL / NULLIF(SUM(er.duration_minutes), 0) * 100), 2) as overall_uptime_percentage
FROM epoch_reports er
JOIN validators v ON v.id = er.validator_id
JOIN epochs e ON e.id = er.epoch_id
WHERE e.epoch_number BETWEEN $1 AND $2
GROUP BY v.address, v.name
ORDER BY overall_uptime_percentage DESC;

-- name: get-weekly-report-details
-- Get weekly report with epoch details
-- $1: start epoch_number
-- $2: end epoch_number
SELECT 
    v.address,
    v.name,
    STRING_AGG(e.epoch_number::TEXT, ', ' ORDER BY e.epoch_number) as elected_epochs,
    COUNT(er.epoch_id) as epochs_elected,
    SUM(er.downtime_minutes) as total_downtime
FROM epoch_reports er
JOIN validators v ON v.id = er.validator_id
JOIN epochs e ON e.id = er.epoch_id
WHERE e.epoch_number BETWEEN $1 AND $2
GROUP BY v.address, v.name
ORDER BY total_downtime;