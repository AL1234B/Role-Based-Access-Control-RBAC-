import { useState } from "react";
import { fetchTable } from "../api";

export default function Dashboard({ auth }) {
  const [data, setData] = useState([]);
  const [message, setMessage] = useState("");

  const loadTable = async (table) => {
    setData([]);
    setMessage("");

    try {
      const res = await fetchTable(table, auth);

      // Backend denied access 
      if (!res || res.length === 0) {
        setMessage("403 Forbidden");
        return;
      }

      setData(res);
    } catch {
      setMessage("403 Forbidden");
    }
  };

  return (
    <div className="dashboard">
      <h2>Dashboard</h2>

      <div style={{ marginBottom: "12px" }}>
        <button onClick={() => loadTable("employees")}>Employees</button>
        <button onClick={() => loadTable("projects")}>Projects</button>
        <button onClick={() => loadTable("orders")}>Orders</button>
      </div>

      {message && <p className="error">{message}</p>}

      {data.length > 0 && (
        <table>
          <thead>
            <tr>
              {Object.keys(data[0]).map((col) => (
                <th key={col}>{col}</th>
              ))}
            </tr>
          </thead>

          <tbody>
            {data.map((row) => (
              <tr key={row.id}>
                {Object.values(row).map((val, idx) => (
                  <td key={idx}>{val}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}