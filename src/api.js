const BASE_URL = "http://localhost:8080";

export async function login(username, password) {
  const res = await fetch(`${BASE_URL}/login`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ username, password }),
  });

  if (!res.ok) {
    throw new Error("Login failed");
  }

  return res.json();
}

export async function fetchTable(table, auth) {
  const res = await fetch(`${BASE_URL}/data/${table}`, {
    headers: {
      
      "X-ROLE-ID": String(auth.role_id),
      "X-IS-ADMIN": String(auth.is_admin),
    },
  });

  if (!res.ok) {
    throw new Error("Access denied");
  }

  return res.json();
}