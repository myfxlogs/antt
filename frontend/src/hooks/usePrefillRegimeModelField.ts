import { useEffect } from 'react';
import type { FormInstance } from 'antd/es/form';
import { pickRegimeModelIdForForm } from '@/utils/marketRegimeWorkspace';

/**
 * 体制模型列表异步到达后，若表单字段仍为空，则写入默认值：
 * 优先工作台快照中的 modelId（若在列表内），否则取列表首项。
 */
export function usePrefillRegimeModelField(
  form: FormInstance,
  fieldName: string,
  models: readonly { id: string }[],
): void {
  useEffect(() => {
    const pick = pickRegimeModelIdForForm(models.map((m) => m.id));
    const cur = form.getFieldValue(fieldName);
    if (pick && (cur === undefined || cur === null || cur === '')) {
      form.setFieldsValue({ [fieldName]: pick });
    }
  }, [form, fieldName, models]);
}
