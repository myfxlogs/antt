import React from 'react';
import ReactECharts from 'echarts-for-react';

interface ICTimeSeriesProps {
  data: number[];
  labels?: string[];
  height?: number;
}

const ICTimeSeries: React.FC<ICTimeSeriesProps> = ({ data, labels, height = 250 }) => {
  const option = {
    backgroundColor: 'transparent',
    grid: { left: 50, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: labels || data.map((_, i) => i), axisLine: { lineStyle: { color: '#444' } } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: '#444' } }, splitLine: { lineStyle: { color: '#222' } } },
    series: [{
      type: 'line', data, smooth: false,
      lineStyle: { color: '#1677ff', width: 1 },
      areaStyle: { color: 'rgba(22,119,255,0.08)' },
      showSymbol: false,
    }],
    tooltip: { trigger: 'axis' },
  };
  return <ReactECharts option={option} style={{ height }} />;
};

export default ICTimeSeries;
