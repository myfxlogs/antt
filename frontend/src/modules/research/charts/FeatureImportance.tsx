import React from 'react';
import ReactECharts from 'echarts-for-react';

interface FeatureImportanceProps {
  features: Record<string, number>;
  height?: number;
}

const FeatureImportance: React.FC<FeatureImportanceProps> = ({ features, height = 250 }) => {
  const entries = Object.entries(features).sort((a, b) => b[1] - a[1]);
  const option = {
    backgroundColor: 'transparent',
    grid: { left: 100, right: 20, top: 10, bottom: 20 },
    xAxis: { type: 'value', axisLine: { lineStyle: { color: '#444' } }, splitLine: { lineStyle: { color: '#222' } } },
    yAxis: { type: 'category', data: entries.map(e => e[0]).reverse(), axisLine: { lineStyle: { color: '#444' } } },
    series: [{
      type: 'bar', data: entries.map(e => e[1]).reverse(),
      itemStyle: { color: '#1677ff' },
    }],
    tooltip: { trigger: 'axis' },
  };
  return <ReactECharts option={option} style={{ height }} />;
};

export default FeatureImportance;
