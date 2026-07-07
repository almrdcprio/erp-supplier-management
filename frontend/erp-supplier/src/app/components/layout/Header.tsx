"use client";

import { Layout, Avatar, Space, Typography } from "antd";
import { UserOutlined } from "@ant-design/icons";

const { Header } = Layout;
const { Text } = Typography;

export default function AppHeader() {
  return (
    <Header
      style={{
        background: "#fff",
        borderBottom: "1px solid #f0f0f0",
        padding: "0 24px",
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
      }}
    >
      <Text
        style={{
          fontSize: 20,
          fontWeight: 600,
        }}
      >
        Supplier Management
      </Text>

      <Space>
        <Avatar icon={<UserOutlined />} />
        <Text>John Doe</Text>
      </Space>
    </Header>
  );
}