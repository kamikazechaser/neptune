-- migration: create internal_epoch_tracker table
CREATE TABLE internal_epoch_tracker (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    epoch_number INTEGER UNIQUE NOT NULL,
    last_rpc_collection_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_internal_epoch_tracker_epoch ON internal_epoch_tracker(epoch_number);
CREATE INDEX idx_internal_epoch_tracker_collection ON internal_epoch_tracker(last_rpc_collection_at DESC);

CREATE TRIGGER update_internal_epoch_tracker_timestamp
    BEFORE UPDATE ON internal_epoch_tracker
    FOR EACH ROW
    EXECUTE PROCEDURE update_timestamp();


-- Delete all data from tables that will be externally managed
DELETE FROM epoch_reports;
DELETE FROM validator_epochs;
DELETE FROM epochs;

ALTER TABLE validator_epochs 
ADD COLUMN validator_address TEXT;

ALTER TABLE validator_epochs 
ALTER COLUMN validator_address SET NOT NULL;

ALTER TABLE validator_epochs 
DROP CONSTRAINT validator_epochs_validator_id_fkey;

ALTER TABLE validator_epochs 
DROP CONSTRAINT validator_epochs_validator_id_epoch_id_key;

ALTER TABLE validator_epochs 
DROP COLUMN validator_id;

DROP INDEX IF EXISTS idx_validator_epochs_validator;

CREATE INDEX idx_validator_epochs_validator ON validator_epochs(validator_address);

ALTER TABLE validator_epochs 
ADD CONSTRAINT validator_epochs_validator_address_epoch_id_key 
UNIQUE (validator_address, epoch_id);
