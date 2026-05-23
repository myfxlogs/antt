import React from 'react';
import { Table, Tag } from 'antd';

const Catalog: React.FC = () => (
  <div style={{ padding: 16, color: '#c9d1d9' }}>
    <Table size="small" dataSource={[
      { key:'1', type:'Factor', id:'mom_20', status:'approved', owner:'user-1' },
      { key:'2', type:'Factor', id:'rev_5', status:'approved', owner:'user-1' },
      { key:'3', type:'Factor', id:'vol_20', status:'draft', owner:'user-1' },
      { key:'4', type:'Signal', id:'sig_mom_breakout', status:'reviewed', owner:'user-1' },
      { key:'5', type:'Model', id:'gbdt_xs_v1', status:'approved', owner:'user-1' },
    ]} columns={[
      { title:'Type', dataIndex:'type', key:'type', render:(v:string)=><Tag color={v==='Factor'?'blue':v==='Signal'?'purple':'orange'}>{v}</Tag> },
      { title:'ID', dataIndex:'id', key:'id', render:(v:string)=><span style={{fontFamily:'monospace'}}>{v}</span> },
      { title:'Status', dataIndex:'status', key:'status', render:(v:string)=><Tag color={v==='approved'?'green':v==='draft'?'default':'gold'}>{v}</Tag> },
      { title:'Owner', dataIndex:'owner', key:'owner' },
    ]} />
  </div>
);

export default Catalog;
