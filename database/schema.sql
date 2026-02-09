USE rbac_db;

-- TABLES
CREATE TABLE IF NOT EXISTS roles (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(50) NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
  id INT AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(50) NOT NULL,
  password VARCHAR(100) NOT NULL,
  role_id INT,
  is_admin BOOLEAN DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS role_permissions (
  id INT AUTO_INCREMENT PRIMARY KEY,
  role_id INT NOT NULL,
  config JSON NOT NULL
);

CREATE TABLE IF NOT EXISTS employees (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(100),
  email VARCHAR(100),
  salary INT
);

CREATE TABLE IF NOT EXISTS projects (
  id INT AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(100),
  budget INT,
  status VARCHAR(50)
);

CREATE TABLE IF NOT EXISTS orders (
  id INT AUTO_INCREMENT PRIMARY KEY,
  customer VARCHAR(100),
  amount INT,
  status VARCHAR(50)
);

-- ROLES

INSERT INTO roles (id, name) VALUES
(1, 'viewer'),
(2, 'editor'),
(3, 'manager');

-- USERS

-- Admin (full access)
INSERT INTO users (id, username, password, is_admin)
VALUES (1, 'admin', 'admin123', true);

--user (viewer)
INSERT INTO users (id, username, password, role_id, is_admin)
VALUES (2, 'user1', 'user123', 1, false);

-- Manager
INSERT INTO users (id, username, password, role_id, is_admin)
VALUES (3, 'manager1', 'manager123', 3, false);


-- SAMPLE DATA

INSERT INTO employees (name, email, salary) VALUES
('John', 'john@mail.com', 50000),
('Sam', 'sam@mail.com', 60000);

INSERT INTO projects (title, budget, status) VALUES
('CRM Build', 200000, 'Active'),
('Website', 50000, 'Pending');

INSERT INTO orders (customer, amount, status) VALUES
('TCS', 100000, 'Completed'),
('Infosys', 200000, 'Pending');

-- ROLE PERMISSIONS

--ROLE 1: VIEWER (user1)
INSERT INTO role_permissions (role_id, config) VALUES
(
  1,
  '{
    "employees": {
      "table": { "view": true, "edit": false },
      "fields": {
        "id": { "view": true },
        "name": { "view": true },
        "email": { "view": true },
        "salary": { "view": false }
      }
    },
    "projects": {
      "table": { "view": true, "edit": false },
      "fields": {
        "id": { "view": true },
        "title": { "view": true },
        "status": { "view": true },
        "budget": { "view": false }
      }
    },
    "orders": {
      "table": { "view": false }
    }
  }'
);

-- 🔹 ROLE 3: MANAGER
INSERT INTO role_permissions (role_id, config) VALUES
(
  3,
  '{
    "employees": {
      "table": { "view": true, "edit": false },
      "fields": {
        "id": { "view": true },
        "name": { "view": true },
        "email": { "view": true },
        "salary": { "view": false }
      }
    },
    "projects": {
      "table": { "view": true, "edit": false },
      "fields": {
        "id": { "view": true },
        "title": { "view": true },
        "status": { "view": true },
        "budget": { "view": true }
      }
    },
    "orders": {
      "table": { "view": true, "edit": false },
      "fields": {
        "id": { "view": true },
        "customer": { "view": true },
        "amount": { "view": false },
        "status": { "view": true }
      }
    }
  }'
);