"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import {
  DashboardOutlined,
  TeamOutlined,
  SettingOutlined,
  CheckCircleOutlined,
  ApartmentOutlined,
  QuestionCircleOutlined,
} from "@ant-design/icons";

import { Layout, Menu } from "antd";

const { Sider } = Layout;

export default function Sidebar() {
  const pathname = usePathname();

  return (
    <Sider
      width={260}
      style={{
        minHeight: "100vh",
      }}
    >
      <div
        style={{
          height: 70,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          color: "#fff",
          fontSize: 22,
          fontWeight: 700,
        }}
      >
        ERP Supplier
      </div>

      <Menu
        theme="dark"
        mode="inline"
        selectedKeys={[pathname]}
        defaultOpenKeys={["supplier"]}
        items={[
          {
            key: "/dashboard",
            icon: <DashboardOutlined />,
            label: <Link href="/dashboard">Dashboard</Link>,
          },

          {
            key: "supplier",
            icon: <TeamOutlined />,
            label: "Supplier Management",

            children: [
              {
                key: "/supplier-management/dashboard",
                label: (
                  <Link href="/supplier-management/dashboard">
                    Dashboard
                  </Link>
                ),
              },

              {
                key: "/supplier-management/supplier-list",
                label: (
                  <Link href="/supplier-management/supplier-list">
                    Supplier List
                  </Link>
                ),
              },

              {
                key: "/supplier-management/review-approval",
                label: (
                  <Link href="/supplier-management/review-approval">
                    Review & Approval
                  </Link>
                ),
              },

              {
                key: "/supplier-management/configurations",
                label: (
                  <Link href="/supplier-management/configurations">
                    Configurations
                  </Link>
                ),
              },
            ],
          },

          {
            key: "funnel",
            icon: <ApartmentOutlined />,
            label: "Funnel Management",
          },

          {
            key: "help",
            icon: <QuestionCircleOutlined />,
            label: "Help & Support",
          },
        ]}
      />
    </Sider>
  );
}