ALTER TABLE bank_accounts
ADD CONSTRAINT fk_bank_accounts_legal_entity
FOREIGN KEY (legal_entity_id)
REFERENCES legal_entities (uuid)
ON DELETE CASCADE;
