import React from 'react';
import { Card, Progress, Steps, Alert } from 'antd';
import { LoadingOutlined, CheckCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

export interface BuildProgressState {
  step: number;
  totalSteps: number;
  label: string;
  current: number;
  subTotal: number;
  detail: string;
  done: boolean;
  error: string;
}

/**
 * Shows a vertical progress steps panel during dataset build.
 * Renders nothing when build is not active.
 */
const BuildProgressPanel: React.FC<{ progress: BuildProgressState | null }> = ({ progress }) => {
  const { t } = useTranslation();
  if (!progress) return null;

  if (progress.error) {
    return (
      <Alert
        type="error"
        message={t('research.dataset.buildFailed', '构建失败')}
        description={progress.error}
        style={{ marginBottom: 12 }}
        closable
      />
    );
  }
  if (progress.done) return null;

  const stepLabelMap: Record<string, string> = {
    resolve_symbols: t('research.dataset.step.resolveSymbols', '解析品种'),
    validate_range: t('research.dataset.step.validateRange', '验证范围'),
    fetch_klines: t('research.dataset.step.fetchKlines', '拉取K线'),
    normalize: t('research.dataset.step.normalize', '数据清洗'),
    evaluate_quality: t('research.dataset.step.evaluateQuality', '质量评估'),
    create_dataset: t('research.dataset.step.createDataset', '创建数据集'),
    save_bars: t('research.dataset.step.saveBars', '保存K线'),
    done: t('research.dataset.step.done', '完成'),
  };
  const stepKeys = Object.keys(stepLabelMap);
  const stepLabels = Object.values(stepLabelMap);

  return (
    <Card size="small" style={{ marginBottom: 12 }}>
      <div style={{ marginBottom: 12 }}>
        <Progress
          percent={Math.round((progress.step / (progress.totalSteps || 7)) * 100)}
          format={() => `${progress.step}/${progress.totalSteps || 7}`}
          status="active"
          strokeColor={{ '0%': '#108ee9', '100%': '#87d068' }}
        />
      </div>
      <Steps
        size="small"
        direction="vertical"
        current={progress.step - 1}
        items={stepKeys.map((key, idx) => ({
          title: stepLabels[idx],
          description: key === progress.label
            ? (key === 'fetch_klines' && progress.subTotal > 0
              ? `${progress.current}/${progress.subTotal} — ${progress.detail}`
              : progress.detail)
            : undefined,
          icon: key === progress.label
            ? <LoadingOutlined />
            : idx < progress.step - 1
            ? <CheckCircleOutlined style={{ color: '#52c41a' }} />
            : undefined,
        }))}
      />
    </Card>
  );
};

export default BuildProgressPanel;
