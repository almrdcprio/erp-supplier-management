"use client";

import { useEffect } from "react";
import { message } from "antd";
import { useState } from "react";
import api from "../../../../services/api";

import {
  Modal,
  Form,
  Input,
  Upload,
  Button,
  Tabs,
  Row,
  Col,
  Select,
} from "antd";

import {
  InboxOutlined,
} from "@ant-design/icons";

const { Dragger } = Upload;

interface Props {
  open: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

export default function SupplierModal({
  open,
  onClose,
  onSuccess,
}: Props) {

  const [form] = Form.useForm();
  const [groups, setGroups] = useState([]);
  const [materials, setMaterials] = useState([]);
  

  useEffect(() => {
    if (open) {
        loadGroups();
        loadMaterials();
    } else {
        form.resetFields();
    }
  }, [open]);

    async function loadGroups() {
        try {
            const res = await api.get("/parent/groups");
            setGroups(res.data.data);
        } catch (err) {
            console.log(err);
        }
    }

    async function loadMaterials() {
        try {
            const res = await api.get("/parent/materials");
            setMaterials(res.data.data);
        } catch (err) {
            console.log(err);
        }
    }

    async function handleSubmit(values: any) {

    const payload = {
        supplier_code: values.supplier_code,
        supplier_name: values.supplier_name,
        nickname: values.nickname,
        logo: "",
        status: values.status,

        addresses: [
        {
            address_name: values.address_name,
            address: values.address,
            is_main: true,
        },
        ],

        contacts: [
        {
            contact_name: values.contact_name,
            job_position: values.job_position,
            email: values.email,
            phone: values.phone,
            mobile: values.mobile,
            is_main: true,
        },
        ],

        groups: [
        {
            group_id: values.group_id,
        },
        ],

        materials: (values.material_ids || []).map((id: number) => ({
        material_id: id,
        })),

        attributes: [
        {
            attribute_name: "Notes",
            attribute_value: values.notes || "",
        },
        ],
    };

    try {
        await api.post("/suppliers", payload);
        message.success("Supplier created successfully");
        onSuccess();
        onClose();
    } catch (err: any) {
        console.log(err);
        message.error(
        err.response?.data?.message || "Failed create supplier"
        );
    }

    }

  return (
    <Modal
      title="New Supplier"
      open={open}
      onCancel={onClose}
      width={1100}
      destroyOnHidden
      footer={[
        <Button key="cancel" onClick={onClose}>
          Cancel
        </Button>,

        <Button
          key="save"
          type="primary"
          htmlType="submit"
          form="supplier-form"
        >
          Save Supplier
        </Button>,
      ]}
    >
      <Form
        id="supplier-form"
        layout="vertical"
        form={form}
        onFinish={handleSubmit}
      >
        <Row gutter={16}>
          <Col span={12}>
            <Form.Item
                label="Supplier Code"
                name="supplier_code"
                rules={[
                    {
                    required: true,
                    message: "Supplier Code is required",
                    },
                ]}
                >
                <Input />
            </Form.Item>
            <Form.Item
              label="Supplier Name"
              name="supplier_name"
              rules={[
                {
                  required: true,
                  message: "Supplier Name is required",
                },
              ]}
            >
              <Input />
            </Form.Item>
          </Col>

          <Col span={12}>
            <Form.Item
              label="Nick Name"
              name="nickname"
            >
              <Input />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item
          label="Logo"
          name="logo"
        >
          <Dragger
            beforeUpload={() => false}
            maxCount={1}
          >
            <p>
              <InboxOutlined
                style={{
                  fontSize: 40,
                }}
              />
            </p>

            <p>
              Click or Drag image here
            </p>
          </Dragger>
        </Form.Item>

        <Tabs
          items={[
            {
              key: "1",
              label: "Address",
              children: (
                <Row gutter={16}>
                  <Col span={24}>
                    <Form.Item
                      label="Address"
                      name="address"
                    >
                      <Input.TextArea rows={4} />
                    </Form.Item>
                  </Col>

                  <Col span={8}>
                    <Form.Item
                      label="Address Name"
                      name="address_name"
                    >
                      <Input />
                    </Form.Item>
                  </Col>

                  <Col span={8}>
                    <Form.Item
                      label="Province"
                      name="province"
                    >
                      <Input />
                    </Form.Item>
                  </Col>

                  <Col span={8}>
                    <Form.Item
                      label="Postal Code"
                      name="postal_code"
                    >
                      <Input />
                    </Form.Item>
                  </Col>
                </Row>
              ),
            },

            {
              key: "2",
              label: "Contact",
              children: (
                <Row gutter={16}>
                  <Col span={12}>
                    <Form.Item
                      label="Contact Name"
                      name="contact_name"
                    >
                      <Input />
                    </Form.Item>
                  </Col>

                  <Col span={12}>
                    <Form.Item
                      label="Position"
                      name="job_position"
                    >
                      <Input />
                    </Form.Item>
                  </Col>

                  <Col span={12}>
                    <Form.Item
                      label="Phone"
                      name="phone"
                    >
                      <Input />
                    </Form.Item>
                    <Form.Item
                        label="Mobile"
                        name="mobile"
                        >
                        <Input />
                    </Form.Item>
                  </Col>

                  <Col span={12}>
                    <Form.Item
                      label="Email"
                      name="email"
                    >
                      <Input />
                    </Form.Item>
                  </Col>
                </Row>
              ),
            },

            {
              key: "3",
              label: "Group",
              children: (
                <Form.Item
                  label="Supplier Group"
                  name="group_id"
                >
                  <Select 
                    placeholder="Select Group"
                    options={groups.map((item: any) => ({
                        value: item.id,
                        label: item.group_name,
                    }))}
                  />
                </Form.Item>
              ),
            },

            {
              key: "4",
              label: "Material",
              children: (
                <Form.Item
                  label="Material"
                  name="material_ids"
                >
                <Select
                    mode="multiple"
                    placeholder="Select Material"
                    options={materials.map((item: any) => ({
                        value: item.id,
                        label: item.material_name,
                    }))}
                />
                </Form.Item>
              ),
            },

            {
              key: "5",
              label: "Others",
              children: (
                <>
                  <Form.Item
                    label="Status"
                    name="status"
                    initialValue="ACTIVE"
                  >
                    <Select
                      options={[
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
                  </Form.Item>

                  <Form.Item
                    label="Notes"
                    name="notes"
                  >
                    <Input.TextArea
                      rows={5}
                    />
                  </Form.Item>
                </>
              ),
            },
          ]}
        />
      </Form>
    </Modal>
  );
}