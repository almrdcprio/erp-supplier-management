CREATE TABLE suppliers (
    id SERIAL PRIMARY KEY,
    supplier_code VARCHAR(30) UNIQUE NOT NULL,
    supplier_name VARCHAR(255) NOT NULL,
    nickname VARCHAR(100),
    logo TEXT,
    status VARCHAR(30) DEFAULT 'IN_PROGRESS',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE supplier_addresses (
    id SERIAL PRIMARY KEY,
    supplier_id INTEGER NOT NULL REFERENCES suppliers(id) ON DELETE CASCADE,
    address_name VARCHAR(100),
    address TEXT,
    is_main BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE supplier_contacts (
    id SERIAL PRIMARY KEY,
    supplier_id INTEGER NOT NULL REFERENCES suppliers(id) ON DELETE CASCADE,
    contact_name VARCHAR(150),
    job_position VARCHAR(100),
    email VARCHAR(150),
    phone VARCHAR(50),
    mobile VARCHAR(50),
    is_main BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE groups (
    id SERIAL PRIMARY KEY,
    group_name VARCHAR(100),
    value VARCHAR(100)
);

CREATE TABLE supplier_groups (
    id SERIAL PRIMARY KEY,
    supplier_id INTEGER REFERENCES suppliers(id) ON DELETE CASCADE,
    group_id INTEGER REFERENCES groups(id),
    active BOOLEAN DEFAULT TRUE
);

CREATE TABLE materials (
    id SERIAL PRIMARY KEY,
    material_code VARCHAR(30),
    material_name VARCHAR(255)
);

CREATE TABLE supplier_materials (
    id SERIAL PRIMARY KEY,
    supplier_id INTEGER REFERENCES suppliers(id) ON DELETE CASCADE,
    material_id INTEGER REFERENCES materials(id),
    active BOOLEAN DEFAULT TRUE
);

CREATE TABLE supplier_attributes (
    id SERIAL PRIMARY KEY,
    supplier_id INTEGER REFERENCES suppliers(id) ON DELETE CASCADE,
    attribute_name VARCHAR(100),
    attribute_value TEXT,
    active BOOLEAN DEFAULT TRUE
);