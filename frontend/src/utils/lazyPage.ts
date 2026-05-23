import { lazy, type ComponentType } from 'react';

/** 创建 lazy 页面导入的辅助函数 */
export function lazyPage(importer: () => Promise<{ default: ComponentType<unknown> }>) {
  return lazy(importer);
}
