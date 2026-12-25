import type { Drive } from './model';
import { formatSize } from './model';

interface Props {
  target: Drive;
  onConfirm: () => void;
  onCancel: () => void;
}

export function Confirm({ target, onConfirm, onCancel }: Props) {
  return (
    <view>
      <text>Target: {target.name} ({formatSize(target.sizeBytes)})</text>
      <text>Device: {target.identifier}</text>
      <text>This will erase everything on the target.</text>
      <view>
        <text bindtap={onCancel}>Cancel</text>
        <text bindtap={onConfirm}>Flash</text>
      </view>
    </view>
  );
}
