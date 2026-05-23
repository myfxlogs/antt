import React from 'react';
import ReactECharts from 'echarts-for-react';

interface DistributionPlotProps {
  data: number[];
  bins?: number;
  height?: number;
}

const DistributionPlot: React.FC<DistributionPlotProps> = ({ data, bins = 30, height = 250 }) => {
  const min = Math.min(...data);
  const max = Math.max(...data);
  const step = (max - min) / bins;
  const histogram = Array(bins).fill(0);
  data.forEach(v => { const i = Math.min(Math.floor((v - min) / step), bins - 1); histogram[i]++; });
  const labels = Array.from({ length: bins }, (_, i) => (min + i * step).toFixed(2));

  const option = {
    backgroundColor: 'transparent',
    grid: { left: 50, right: 20, top: 10, bottom: 30 },
    xAxis: { type: 'category', data: labels, axisLine: { lineStyle: { color: '#444' } } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: '#444' } }, splitLine: { lineStyle: { color: '#222' } } },
    series: [{ type: 'bar', data: histogram, itemStyle: { color: '#722ed1' } }],
    tooltip: { trigger: 'axis' },
  };
  return <ReactECharts option={option} style={{ height }} />;
};

export default DistributionPlot;
