INSERT INTO groups(group_name,value)
VALUES
('Industry','Manufacture'),
('Industry','Trading'),
('Industry','Retail'),
('Company Group','Telkom Group'),
('Company Group','Non Telkom Group')
ON CONFLICT DO NOTHING;

INSERT INTO materials(material_code,material_name)
VALUES
('IT001','Computer'),
('IT002','Notebook'),
('IT003','Printer')
ON CONFLICT DO NOTHING;