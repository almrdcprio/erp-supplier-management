"use client";

import { Layout } from "antd";

import Sidebar from "./Sidebar";
import AppHeader from "./Header";

const { Content } = Layout;

export default function MainLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Sidebar />

      <Layout>
        <AppHeader />

        <Content
          style={{
            margin: 24,
            padding: 24,
            background: "#ffffff",
            borderRadius: 10,
          }}
        >
          {children}
        </Content>
      </Layout>
    </Layout>
  );
}