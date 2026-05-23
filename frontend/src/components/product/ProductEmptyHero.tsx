import { Button, Space } from 'antd';

type Props = {
  /** Optional branded empty illustration (SVG/PNG). */
  imageSrc?: string;
  imageAlt?: string;
  title: string;
  description: string;
  primaryLabel: string;
  onPrimary: () => void;
  secondaryLabel?: string;
  onSecondary?: () => void;
};

/** P5：空状态 + 明确 CTA，替代默认空表格感。 */
export function ProductEmptyHero({
  imageSrc,
  imageAlt,
  title,
  description,
  primaryLabel,
  onPrimary,
  secondaryLabel,
  onSecondary,
}: Props) {
  return (
    <div className="flex flex-col items-center justify-center py-8 px-4 text-center">
      {imageSrc ? (
        <img src={imageSrc} alt={imageAlt || ''} width={120} height={96} className="mb-4 object-contain opacity-95" />
      ) : null}
      <div className="text-base font-medium mb-2" style={{ color: '#141D22' }}>
        {title}
      </div>
      <div className="text-sm mb-4 max-w-md" style={{ color: '#5A6B75' }}>
        {description}
      </div>
      <Space wrap className="justify-center">
        <Button type="primary" onClick={onPrimary}>
          {primaryLabel}
        </Button>
        {secondaryLabel && onSecondary ? <Button onClick={onSecondary}>{secondaryLabel}</Button> : null}
      </Space>
    </div>
  );
}
