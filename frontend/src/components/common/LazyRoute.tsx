import { Suspense, type ComponentType, type LazyExoticComponent } from 'react';
import { Spin } from 'antd';

const FALLBACK = (
  <div className="flex items-center justify-center py-10">
    <Spin size="large" />
  </div>
);

export const FULL_PAGE_FALLBACK = (
  <div className="min-h-screen flex items-center justify-center">
    <Spin size="large" />
  </div>
);

/** 页面组件类型：lazy() 返回的组件或普通组件 */
type PageComponent = LazyExoticComponent<ComponentType<unknown>> | ComponentType<unknown>;

type LazyRouteProps = {
  component: PageComponent;
  fallback?: React.ReactNode;
};

/** 统一的延迟加载路由包裹组件，替代重复的 <Suspense fallback> 模式 */
export default function LazyRoute({ component: Component, fallback }: LazyRouteProps) {
  return (
    <Suspense fallback={fallback ?? FALLBACK}>
      <Component />
    </Suspense>
  );
}


