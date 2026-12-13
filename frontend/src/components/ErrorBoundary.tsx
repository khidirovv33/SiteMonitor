import { Component, type ErrorInfo, type ReactNode } from "react";
import { AlertTriangle, RefreshCw } from "lucide-react";

interface Props {
  children: ReactNode;
  fullPage?: boolean;
}

interface State {
  error: Error | null;
}

// Ловит ошибки рендера, чтобы вместо белого экрана показать сообщение.
class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("UI error:", error, info.componentStack);
  }

  render() {
    if (!this.state.error) return this.props.children;

    return (
      <div className={this.props.fullPage ? "fullpage-center" : ""}>
        <div className="card">
          <div className="empty-state">
            <div className="empty-icon danger">
              <AlertTriangle size={26} />
            </div>
            <h3>Something went wrong</h3>
            <p>This page failed to load. Reloading usually helps.</p>
            <button className="btn btn-primary" onClick={() => window.location.reload()}>
              <RefreshCw size={16} />
              Reload page
            </button>
          </div>
        </div>
      </div>
    );
  }
}

export default ErrorBoundary;
