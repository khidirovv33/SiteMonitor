import { useState } from "react";
import { Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { Activity, BarChart3, BellRing, Clock } from "lucide-react";

import { apiRequest } from "../services/api";
import { ErrorBanner } from "../components/ui";
import { getSessionState, saveSession } from "../utils/session";

interface LoginResponse {
  message: string;
  user: {
    id: number;
    email: string;
    created_at: string;
  };
  token: string;
}

function Login() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const expired = searchParams.get("expired") === "1";

  const [isRegister, setIsRegister] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);

  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    if (isRegister && password !== confirmPassword) {
      setError("Passwords do not match.");
      return;
    }

    setLoading(true);

    try {
      if (isRegister) {
        await apiRequest("/users", {
          method: "POST",
          body: JSON.stringify({ email, password }),
        });
      }

      const data = await apiRequest<LoginResponse>("/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });

      saveSession(data.token, data.user?.email ?? email);
      navigate("/");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  function switchMode() {
    setIsRegister(!isRegister);
    setError("");
    setPassword("");
    setConfirmPassword("");
  }

  // Уже вошли — сразу на Dashboard.
  if (getSessionState(new Date().getTime()) === "valid") {
    return <Navigate to="/" replace />;
  }

  return (
    <div className="auth-page">
      <div className="auth-form-side">
        <div className="auth-form-box">
          <div className="logo">
            <div className="logo-mark">
              <Activity size={18} />
            </div>
            SiteMonitor
          </div>

          <h1 className="auth-title">
            {isRegister ? "Create account" : "Welcome back"}
          </h1>
          <p className="auth-description">
            {isRegister
              ? "Create your SiteMonitor account"
              : "Sign in to your SiteMonitor account"}
          </p>

          {expired && !error && (
            <div className="info-banner">Your session has expired. Please sign in again.</div>
          )}

          <form onSubmit={handleSubmit}>
            <div className="form-group">
              <label htmlFor="email">Email</label>
              <input
                id="email"
                className="input"
                type="email"
                placeholder="you@example.com"
                autoComplete="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label htmlFor="password">Password</label>
              <div className="input-group">
                <input
                  id="password"
                  type={showPassword ? "text" : "password"}
                  placeholder="Enter your password"
                  autoComplete={isRegister ? "new-password" : "current-password"}
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  required
                />
                <button
                  type="button"
                  className="input-action"
                  onClick={() => setShowPassword(!showPassword)}
                >
                  {showPassword ? "Hide" : "Show"}
                </button>
              </div>
            </div>

            {isRegister && (
              <div className="form-group">
                <label htmlFor="confirmPassword">Confirm password</label>
                <input
                  id="confirmPassword"
                  className="input"
                  type={showPassword ? "text" : "password"}
                  placeholder="Repeat your password"
                  autoComplete="new-password"
                  value={confirmPassword}
                  onChange={(event) => setConfirmPassword(event.target.value)}
                  required
                />
              </div>
            )}

            {error && <ErrorBanner message={error} />}

            <button
              className="btn btn-primary btn-block"
              type="submit"
              disabled={loading}
            >
              {loading ? "Please wait..." : isRegister ? "Sign Up" : "Sign In"}
            </button>
          </form>

          <p className="auth-switch">
            {isRegister ? "Already have an account?" : "Don't have an account?"}
            <button type="button" className="link-button" onClick={switchMode}>
              {isRegister ? "Sign In" : "Sign Up"}
            </button>
          </p>
        </div>
      </div>

      <div className="auth-hero">
        <h2 className="hero-title">
          Know your website is down before your users do.
        </h2>
        <p className="hero-text">
          Automatic uptime checks, response-time charts and an incident
          timeline for every website you care about.
        </p>

        <div className="hero-features">
          <div className="hero-feature">
            <div className="hero-feature-icon">
              <Clock size={18} />
            </div>
            <div>
              <b>Checks on a schedule</b>
              <span>From every minute to once an hour</span>
            </div>
          </div>
          <div className="hero-feature">
            <div className="hero-feature-icon">
              <BarChart3 size={18} />
            </div>
            <div>
              <b>Response-time history</b>
              <span>Charts, uptime bars and CSV export</span>
            </div>
          </div>
          <div className="hero-feature">
            <div className="hero-feature-icon">
              <BellRing size={18} />
            </div>
            <div>
              <b>Incident tracking</b>
              <span>See when a site went down and for how long</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default Login;
