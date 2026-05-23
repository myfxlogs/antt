import React from 'react';
import ReactECharts from 'echarts-for-react';

interface HeatMapProps {
  data: number[][];
  xLabels: string[];
  yLabels: string[];
  height?: number;
}

const HeatMap: React.FC<HeatMapProps> = ({ data, xLabels, yLabels, height = 300 }) => {
  const seriesData: [number, number, number][] = [];
  data.forEach((row, i) => row.forEach((val, j) => seriesData.push([j, i, val])));

  const option = {
    backgroundColor: 'transparent',
    grid: { left: 80, right: 40, top: 40, bottom: 40 },
    xAxis: { type: 'category', data: xLabels, axisLine: { lineStyle: { color: '#444' } } },
    yAxis: { type: 'category', data: yLabels, axisLine: { lineStyle: { color: '#444' } } },
    visualMap: { min: -1, max: 1, inRange: { color: ['#d4380d', '#fff', '#1677ff'] }, show: false },
    series: [{ type: 'heatmap', data: seriesData, label: { show: true, fontSize: 10 } }],
    tooltip: { trigger: 'item' },
  };
  return <ReactECharts option={option} style={{ height }} />;
};

export default HeatMap;
