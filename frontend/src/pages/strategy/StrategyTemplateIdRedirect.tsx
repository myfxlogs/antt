import { Navigate, useParams } from 'react-router-dom';

/** 将 `/strategy/templates/:id` 规范到 **单模板工作台锚点**（可分享 URL，WP2.1）。 */
export default function StrategyTemplateIdRedirect() {
  const { templateId } = useParams();
  const id = String(templateId ?? '').trim();
  if (!id) {
    return <Navigate to="/strategy/templates" replace />;
  }
  return <Navigate to={`/strategy/workspace/template/${encodeURIComponent(id)}`} replace />;
}
