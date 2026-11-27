  import {
    BrowserRouter,
    Routes,
    Route,
  } from "react-router-dom";

  import ProtectedRoute from "./components/ProtectedRoute";
  import MainLayout from "./layouts/MainLayout";
  import Dashboard from "./pages/Dashboard";
  import Websites from "./pages/Websites";
  import Login from "./pages/Login";
  import History from "./pages/History";
  import Incidents from "./pages/Incidents";
  import Settings from "./pages/Settings";

  

  function App() {
    return (
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<Login />} />

          <Route element={<ProtectedRoute />}>
            <Route path="/" element={<MainLayout />}>
              <Route index element={<Dashboard />} />
              <Route path="websites" element={<Websites />} />
              <Route path="history" element={<History />} />
              <Route path="incidents" element={<Incidents />} />
             <Route path="settings" element={<Settings />} />
            </Route>
          </Route>
        </Routes>
      </BrowserRouter>
    );
  }

  export default App;