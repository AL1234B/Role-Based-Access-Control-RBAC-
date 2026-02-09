import { useState } from "react";
import Login from "./pages/Login";
import Dashboard from "./pages/Dashboard";

function App() {
  const [auth, setAuth] = useState(null);

  return (
    <div>
      {auth ? (
        <Dashboard auth={auth} />
      ) : (
        <Login onLogin={setAuth} />
      )}
    </div>
  );
}

export default App;
