import React, { useState } from 'react';
import { Layout, Input, Button, Table, Tag, Card, Form, Switch, message, Space, Spin, Typography } from 'antd';
import { SearchOutlined, DownloadOutlined, PlusOutlined, MinusCircleOutlined } from '@ant-design/icons';
import axios from 'axios';
import './App.css';

const { Header, Content } = Layout;
const { Title, Text } = Typography;

function App() {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [products, setProducts] = useState([]);
  const [rawFile, setRawFile] = useState('');
  const [filteredFile, setFilteredFile] = useState('');

  const columns = [
    {
      title: '序号',
      dataIndex: 'index',
      key: 'index',
      width: 60,
      render: (_, __, index) => index + 1,
    },
    {
      title: '产品名称',
      dataIndex: 'name',
      key: 'name',
      ellipsis: true,
    },
    {
      title: '价格',
      dataIndex: 'price',
      key: 'price',
      width: 100,
      render: (price) => `¥${price.toFixed(2)}`,
      sorter: (a, b) => a.price - b.price,
    },
    {
      title: '平台',
      dataIndex: 'platform',
      key: 'platform',
      width: 100,
      render: (platform) => {
        const colors = {
          '淘宝': 'orange',
          '京东': 'red',
          '拼多多': 'green',
        };
        return <Tag color={colors[platform] || 'default'}>{platform}</Tag>;
      },
    },
    {
      title: '店铺',
      dataIndex: 'shop',
      key: 'shop',
      ellipsis: true,
    },
    {
      title: '销量',
      dataIndex: 'sales',
      key: 'sales',
      width: 100,
      sorter: (a, b) => a.sales - b.sales,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      render: (_, record) => (
        <a href={record.url} target="_blank" rel="noopener noreferrer">
          查看详情
        </a>
      ),
    },
  ];

  const handleSearch = async (values) => {
    setLoading(true);
    setProducts([]);
    setRawFile('');
    setFilteredFile('');

    try {
      const response = await axios.post('/api/search', {
        productName: values.productName,
        keywords: values.keywords || [],
        useAI: values.useAI || false,
      });

      if (response.data.success) {
        setProducts(response.data.products);
        setRawFile(response.data.rawFile);
        setFilteredFile(response.data.filteredFile);
        message.success('搜索完成！');
      } else {
        message.error(response.data.message);
      }
    } catch (error) {
      message.error('搜索失败：' + error.message);
    } finally {
      setLoading(false);
    }
  };

  const downloadFile = (filename) => {
    window.open(`/api/download/${filename}`, '_blank');
  };

  return (
    <Layout className="layout">
      <Header style={{ background: '#fff', padding: '0 50px', borderBottom: '1px solid #f0f0f0' }}>
        <Title level={3} style={{ margin: '16px 0' }}>
          商品价格查询系统
        </Title>
      </Header>
      <Content style={{ padding: '24px 50px', minHeight: 'calc(100vh - 64px)' }}>
        <Card style={{ marginBottom: 24 }}>
          <Form
            form={form}
            layout="vertical"
            onFinish={handleSearch}
            initialValues={{ useAI: false }}
          >
            <Form.Item
              label="产品名称"
              name="productName"
              rules={[{ required: true, message: '请输入产品名称' }]}
            >
              <Input
                placeholder="请输入要搜索的产品名称"
                prefix={<SearchOutlined />}
                size="large"
              />
            </Form.Item>

            <Form.Item label="产品细节与关键字（用于AI过滤）">
              <Form.List name="keywords">
                {(fields, { add, remove }) => (
                  <>
                    {fields.map(({ key, name, ...restField }) => (
                      <Space key={key} style={{ display: 'flex', marginBottom: 8 }} align="baseline">
                        <Form.Item
                          {...restField}
                          name={[name]}
                          rules={[{ required: true, message: '请输入关键字' }]}
                          style={{ marginBottom: 0 }}
                        >
                          <Input placeholder="如：白色、256GB、Type-C" style={{ width: 300 }} />
                        </Form.Item>
                        <MinusCircleOutlined onClick={() => remove(name)} />
                      </Space>
                    ))}
                    <Form.Item>
                      <Button type="dashed" onClick={() => add()} block icon={<PlusOutlined />}>
                        添加关键字
                      </Button>
                    </Form.Item>
                  </>
                )}
              </Form.List>
            </Form.Item>

            <Form.Item label="启用AI智能过滤" name="useAI" valuePropName="checked">
              <Switch />
            </Form.Item>

            <Form.Item>
              <Button type="primary" htmlType="submit" loading={loading} size="large" icon={<SearchOutlined />}>
                开始搜索
              </Button>
            </Form.Item>
          </Form>
        </Card>

        {(rawFile || filteredFile) && (
          <Card style={{ marginBottom: 24 }}>
            <Space>
              <Text>下载文件：</Text>
              {rawFile && (
                <Button
                  icon={<DownloadOutlined />}
                  onClick={() => downloadFile(rawFile)}
                >
                  原始数据 Excel
                </Button>
              )}
              {filteredFile && (
                <Button
                  type="primary"
                  icon={<DownloadOutlined />}
                  onClick={() => downloadFile(filteredFile)}
                >
                  AI过滤结果 Excel
                </Button>
              )}
            </Space>
          </Card>
        )}

        <Card>
          <Spin spinning={loading}>
            <Table
              columns={columns}
              dataSource={products}
              rowKey="id"
              pagination={{
                pageSize: 10,
                showSizeChanger: true,
                showTotal: (total) => `共 ${total} 个产品`,
              }}
              scroll={{ x: 1200 }}
            />
          </Spin>
        </Card>
      </Content>
    </Layout>
  );
}

export default App;