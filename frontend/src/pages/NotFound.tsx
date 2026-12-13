import { Link } from "react-router-dom";
import { Compass } from "lucide-react";
import { EmptyState } from "../components/ui";

function NotFound() {
  return (
    <div className="card">
      <EmptyState
        icon={<Compass size={26} />}
        title="Page not found"
        description="The page you're looking for doesn't exist or has been moved."
        action={
          <Link to="/" className="btn btn-primary">
            Back to Dashboard
          </Link>
        }
      />
    </div>
  );
}

export default NotFound;
