import React from 'react';
import ReactECharts from 'echarts-for-react';

interface GroupBarsProps {
  groups: { label: string; value: number }[];
  height?: number;
}

const GroupBars: React.FC<GroupBarsProps> = ({ groups, height = 250 }) => {
  const option = {
    backgroundColor: 'transparent',
    grid: { left: 60, right: 20, top: 10, bottom: 30 },
    xAxis: { type: 'category', data: groups.map(g => g.label), axisLine: { lineStyle: { color: '#444' } } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: '#444' } }, splitLine: { lineStyle: { color: '#222' } } },
    series: [{
      type: 'bar', data: groups.map(g => g.value),
      itemStyle: { color: (p: any) => p.dataIndex === 0 ? '#d4380d' : p.dataIndex === groups.length - 1 ? '#52c41a' : '#1677ff' },
    }],
    tooltip: { trigger: 'axis' },
  };
  return <ReactECharts option={option} style={{ height }} />;
};

export default GroupBars;
