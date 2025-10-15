CREATE TABLE bank_accounts (
    uuid UUID PRIMARY KEY DEFAULT uuid_generate_v4(),       
    legal_entity_id UUID NOT NULL,                          
    bic VARCHAR(20),                                        
    bank_name VARCHAR(255),                                 
    address VARCHAR(255),                                  
    correspondent_account VARCHAR(34),                     
    current_account VARCHAR(34) NOT NULL,                  
    currency VARCHAR(10),                                   
    comment TEXT,                                          
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),            
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),            
    deleted_at TIMESTAMP,                                   
    CONSTRAINT fk_legal_entity FOREIGN KEY (legal_entity_id)
        REFERENCES legal_entities(uuid)
        ON DELETE CASCADE
);

CREATE INDEX ix_bank_accounts_deleted_at ON bank_accounts(deleted_at);
CREATE INDEX ix_bank_accounts_legal_entity_id ON bank_accounts(legal_entity_id);
CREATE INDEX ix_bank_accounts_current_account ON bank_accounts(current_account);
