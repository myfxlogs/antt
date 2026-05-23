import React from 'react';
import { Button, Typography } from 'antd';
import { CodeOutlined } from '@ant-design/icons';
const { Paragraph } = Typography;

const NotebookPage: React.FC = () => (
  <div style={{padding:40,textAlign:'center'}}>
    <CodeOutlined style={{fontSize:48,color:'#722ed1',marginBottom:16}}/>
    <h3>JupyterLab Notebook</h3>
    <Paragraph type="secondary">Interactive exploration. All submissions go through RBAC-gated static analysis.</Paragraph>
    <Button type="primary" size="large" icon={<CodeOutlined/>} onClick={()=>window.open('/jupyter','_blank')}>Open JupyterLab</Button>
  </div>
);
export default NotebookPage;
