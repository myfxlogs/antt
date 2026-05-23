import React from 'react';
import ReactECharts from 'echarts-for-react';

interface EquityCurveProps {
  data: number[];
  labels?: string[];
  height?: number;
}

const EquityCurve: React.FC<EquityCurveProps> = ({ data, labels, height = 300 }) => {
  const option = {
    backgroundColor: 'transparent',
    grid: { left: 50, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: labels || data.map((_, i) => i), axisLine: { lineStyle: { color: '#444' } } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: '#444' } }, splitLine: { lineStyle: { color: '#222' } } },
    series: [{
      type: 'line', data, smooth: true,
      lineStyle: { color: '#52c41a', width: 1.5 },
      areaStyle: { color: 'rgba(82,196,26,0.1)' },
      showSymbol: false,
    }],
    tooltip: { trigger: 'axis' },
  };
  return <ReactECharts option={option} style={{ height }} />;
};

export default EquityCurve;
