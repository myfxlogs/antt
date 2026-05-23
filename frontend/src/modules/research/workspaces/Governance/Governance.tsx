import React from 'react';
import { Statistic, Row, Col, Table, Tag } from 'antd';

const Governance: React.FC = () => (
  <div style={{ padding: 16, color: '#c9d1d9' }}>
    <Row gutter={16} style={{ marginBottom: 16 }}>
      <Col span={4}><Statistic title="PIT Pass Rate" value="100%" valueStyle={{ color: '#52c41a', fontSize: 18 }} /></Col>
      <Col span={4}><Statistic title="Leak Detected" value={0} valueStyle={{ color: '#52c41a', fontSize: 18 }} /></Col>
      <Col span={4}><Statistic title="Active Trials" value={42} valueStyle={{ color: '#1677ff', fontSize: 18 }} /></Col>
      <Col span={4}><Statistic title="Data Drift" value="0" valueStyle={{ color: '#52c41a', fontSize: 18 }} /></Col>
      <Col span={4}><Statistic title="Audit Chain" value="OK" valueStyle={{ color: '#52c41a', fontSize: 18 }} /></Col>
      <Col span={4}><Statistic title="AUM Cap %" value="34%" valueStyle={{ color: '#faad14', fontSize: 18 }} /></Col>
    </Row>
    <Table size="small" dataSource={[]} columns={[
      { title:'Subject', dataIndex:'subject', key:'s' },
      { title:'Status', dataIndex:'status', key:'st', render:(v:string)=><Tag color={v==='approved'?'green':'gold'}>{v}</Tag> },
      { title:'Reviewer', dataIndex:'reviewer', key:'r' },
      { title:'Risk Officer', dataIndex:'riskofficer', key:'ro' },
      { title:'Bundle', dataIndex:'bundle', key:'b' },
    ]} />
  </div>
);

export default Governance;
