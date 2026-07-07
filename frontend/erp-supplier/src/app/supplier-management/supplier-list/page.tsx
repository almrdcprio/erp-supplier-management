"use client";

import { useEffect, useState } from "react";
import MainLayout from "../../components/layout/MainLayout";
import api from "../../../../services/api";
import SupplierModal from "../../components/supplier/SupplierModal";

import {
  Row,
  Col,
  Card,
  Table,
  Space,
  Input,
  Button,
  Select,
  Tag,
  Statistic,
  message,
} from "antd";

import {
  PlusOutlined,
  SearchOutlined,
} from "@ant-design/icons";

const { Search } = Input;

interface DashboardSummary {
  total_supplier: number;
  active_supplier: number;
  blocked_supplier: number;
  in_progress_supplier: number;
}

interface Supplier {
  id: number;
  supplier_code: string;
  supplier_name: string;
  nickname: string;
  status: string;
}

export default function SupplierListPage() {
  const [summary, setSummary] = useState<DashboardSummary>({
    total_supplier: 0,
    active_supplier: 0,
    blocked_supplier: 0,
    in_progress_supplier: 0,
  });

  const [suppliers, setSuppliers] = useState<Supplier[]>([]);
  const [loading, setLoading] = useState(false);
  const [openModal, setOpenModal] = useState(false);
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("");

  async function loadDashboard() {
    try {
      const res = await api.get("/dashboard");
      setSummary(res.data.data);
    } catch {
      message.error("Failed load dashboard");
    }
  }

  async function loadSuppliers(keyword = search,
    supplierStatus = status) {
    try {
      setLoading(true);

      const res = await api.get("/suppliers", {
        params: {
            search: keyword,
            status: supplierStatus,
            page:1,
            limit:10
        }
      });

      setSuppliers(res.data.data);

    } catch {

      message.error("Failed load supplier");

    } finally {

      setLoading(false);

    }
  }

  useEffect(() => {
    loadDashboard();
    loadSuppliers();
  }, []);

  return (
    <MainLayout>

      <h2 style={{ marginBottom: 25 }}>
        Supplier List
      </h2>

      <Row gutter={16}>

        <Col span={6}>
          <Card>
            <Statistic
              title="Total Supplier"
              value={summary.total_supplier}
            />
          </Card>
        </Col>

        <Col span={6}>
          <Card>
            <Statistic
              title="Active"
              value={summary.active_supplier}
            />
          </Card>
        </Col>

        <Col span={6}>
          <Card>
            <Statistic
              title="Blocked"
              value={summary.blocked_supplier}
            />
          </Card>
        </Col>

        <Col span={6}>
          <Card>
            <Statistic
              title="In Progress"
              value={summary.in_progress_supplier}
            />
          </Card>
        </Col>

      </Row>

      <Card style={{ marginTop: 25 }}>

        <Space
          style={{
            width: "100%",
            justifyContent: "space-between",
            marginBottom: 20,
          }}
        >

          <Space>

            <Search
              placeholder="Search supplier..."
              allowClear
              onSearch={(value) => {
                loadSuppliers(value, status);
              }}
              style={{ width: 280 }}
              enterButton={<SearchOutlined />}
            />

            <Select
              defaultValue=""
              style={{ width: 170 }}
              options={[
                {
                  value: "",
                  label: "All Status",
                },
                {
                  value: "ACTIVE",
                  label: "Active",
                },
                {
                  value: "BLOCKED",
                  label: "Blocked",
                },
                {
                  value: "IN_PROGRESS",
                  label: "In Progress",
                },
              ]}
            />

          </Space>

          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => setOpenModal(true)}
          >
            New Supplier
          </Button>

        </Space>

        <Table
          loading={loading}
          rowKey="id"
          dataSource={suppliers}
          columns={[
            {
              title: "Code",
              dataIndex: "supplier_code",
            },
            {
              title: "Supplier Name",
              dataIndex: "supplier_name",
            },
            {
              title: "Nickname",
              dataIndex: "nickname",
            },
            {
              title: "Status",
              dataIndex: "status",
              render: (status: string) => {

                if (status === "ACTIVE")
                  return <Tag color="green">ACTIVE</Tag>;

                if (status === "BLOCKED")
                  return <Tag color="red">BLOCKED</Tag>;

                return <Tag color="orange">IN PROGRESS</Tag>;

              },
            },
            {
              title: "Action",
              render: () => (
                <Button type="link">
                  Edit
                </Button>
              ),
            },
          ]}
        />

      </Card>

      <SupplierModal
        open={openModal}
        onClose={() => setOpenModal(false)}
        onSuccess={() => {
          loadDashboard();
          loadSuppliers();
        }}
      />

    </MainLayout>
  );
}