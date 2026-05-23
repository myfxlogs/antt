import { Badge, Button, Card, Empty, Segmented, Space, Table, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router-dom";
import type { StrategyTemplate } from "@/client/strategy";
import { isFeatureEnabled } from "@/config/features";

const { Text } = Typography;

type TemplateGroup = "system" | "user";

type Props = {
  dataSource: StrategyTemplate[];
  templatesCount: number;
  templateGroup: TemplateGroup;
  loading: boolean;
  columns: ColumnsType<StrategyTemplate>;
  highlightTemplateId: string;
  onTemplateGroupChange: (value: TemplateGroup) => void;
  onCreateClick: () => void;
};

export default function StrategyTemplateListCard({
  dataSource,
  templatesCount,
  templateGroup,
  loading,
  columns,
  highlightTemplateId,
  onTemplateGroupChange,
  onCreateClick,
}: Props) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { systemTemplates, userTemplates } = useMemo(() => {
    const system: StrategyTemplate[] = [];
    const user: StrategyTemplate[] = [];
    for (const tpl of dataSource || []) {
      const tags = Array.isArray(tpl.tags) ? tpl.tags : [];
      const isSystem =
        Boolean(tpl.isSystem) ||
        tags.includes("preset") ||
        String(tpl.id || "").startsWith("default-");
      (isSystem ? system : user).push(tpl);
    }
    return { systemTemplates: system, userTemplates: user };
  }, [dataSource]);
  const activeTemplates =
    templateGroup === "system" ? systemTemplates : userTemplates;

  const emptyText = useMemo(() => {
    if (loading) {
      return t("strategy.templates.table.loadingDefault");
    }
    if (templateGroup === "user" && userTemplates.length === 0) {
      const aiPath = isFeatureEnabled("debate_v2") ? "/ai/debate" : "/ai/agents";
      return (
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={
            <Space orientation="vertical" size={4}>
              <Text>{t("strategy.templates.table.emptyUserTitle")}</Text>
              <Text type="secondary">{t("strategy.templates.table.emptyUserHint")}</Text>
            </Space>
          }
        >
          <Space wrap className="justify-center">
            <Button type="primary" onClick={() => onTemplateGroupChange("system")}>
              {t("strategy.templates.table.emptyUserCtaExamples")}
            </Button>
            {isFeatureEnabled("ai") ? (
              <Button onClick={() => navigate(aiPath)}>{t("strategy.templates.table.emptyUserCtaAi")}</Button>
            ) : null}
            <Button onClick={() => onCreateClick()}>{t("strategy.templates.table.emptyUserCtaCreate")}</Button>
          </Space>
        </Empty>
      );
    }
    if (templateGroup === "system" && systemTemplates.length === 0) {
      return (
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={
            <Space orientation="vertical" size={4}>
              <Text>{t("strategy.templates.table.emptySystemTitle")}</Text>
              <Text type="secondary">{t("strategy.templates.table.emptySystemHint")}</Text>
            </Space>
          }
        >
          {userTemplates.length > 0 ? (
            <Button type="primary" onClick={() => onTemplateGroupChange("user")}>
              {t("strategy.templates.tabs.user")}
            </Button>
          ) : null}
        </Empty>
      );
    }
    return t("common.noData");
  }, [
    loading,
    templateGroup,
    userTemplates.length,
    systemTemplates.length,
    t,
    navigate,
    onTemplateGroupChange,
    onCreateClick,
  ]);

  return (
    <Card
      title={
        <TemplateTabs
          t={t}
          group={templateGroup}
          systemCount={systemTemplates.length}
          userCount={userTemplates.length}
          onChange={onTemplateGroupChange}
        />
      }
    >
      <Table
        columns={columns}
        dataSource={activeTemplates}
        rowKey="id"
        loading={loading}
        scroll={{ x: "max-content" }}
        rowClassName={(record) =>
          highlightTemplateId && record.id === highlightTemplateId
            ? "bg-amber-50"
            : ""
        }
        locale={{
          emptyText,
        }}
        pagination={{
          defaultPageSize: 10,
          pageSizeOptions: ["10", "20", "50"],
          showSizeChanger: true,
          showQuickJumper: true,
          showTotal: (total) => t("common.totalItems", { total }),
        }}
      />
      {templatesCount === 0 && templateGroup === "system" && (
        <div
          style={{ textAlign: "center", padding: "16px 0", color: "#8A9AA5" }}
        >
          <Text type="secondary">
            {t("strategy.templates.table.defaultHint")}
          </Text>
        </div>
      )}
    </Card>
  );
}

function TemplateTabs({
  t,
  group,
  systemCount,
  userCount,
  onChange,
}: {
  t: (key: string, fallback?: string) => string;
  group: TemplateGroup;
  systemCount: number;
  userCount: number;
  onChange: (value: TemplateGroup) => void;
}) {
  return (
    <Segmented
      value={group}
      onChange={(v) => onChange(v as TemplateGroup)}
      options={[
        {
          label: (
            <TabLabel
              text={t("strategy.templates.tabs.system")}
              count={systemCount}
              active={group === "system"}
            />
          ),
          value: "system",
        },
        {
          label: (
            <TabLabel
              text={t("strategy.templates.tabs.user")}
              count={userCount}
              active={group === "user"}
            />
          ),
          value: "user",
        },
      ]}
    />
  );
}

function TabLabel({
  text,
  count,
  active,
}: {
  text: string;
  count: number;
  active: boolean;
}) {
  const color = active ? "#1890ff" : "#bfbfbf";
  return (
    <Space size={6}>
      <span>{text}</span>
      <Badge
        count={count}
        showZero
        color={color}
        style={{ backgroundColor: color }}
      />
    </Space>
  );
}
