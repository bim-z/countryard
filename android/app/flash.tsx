import { useState } from '@lynx-js/react';
import { list as listDrives } from '../device/list';
import { validate as validateImage } from '../image/validate';
import { run as runFlash } from '../flash/write';
import { Confirm } from './confirm';
import { explain } from './error';
import { formatSize } from './model';
import type { Drive, Image, Result } from './model';

type Screen = 'Idle' | 'Confirm' | 'Progress' | 'Done';

export function FlashApp() {
  const [image, setImage] = useState<Image | null>(null);
  const [drives, setDrives] = useState<Drive[]>([]);
  const [target, setTarget] = useState<Drive | null>(null);
  const [screen, setScreen] = useState<Screen>('Idle');
  const [bytes, setBytes] = useState(0);
  const [message, setMessage] = useState('');

  async function chooseImage() {
    try {
      const selected = await NativeFlash.pickImage();
      setImage(await validateImage(selected));
      setMessage('');
    } catch (err) {
      setMessage(err instanceof Error ? err.message : String(err));
    }
  }

  async function refreshDrives() {
    setDrives(await listDrives());
  }

  async function start() {
    if (!image || !target) {
      return;
    }
    setScreen('Progress');
    const result: Result = await runFlash(
      {
        image,
        target,
        state: 'AwaitingConfirmation',
        bytesWritten: 0,
        totalBytes: image.sizeBytes,
      },
      (written) => setBytes(written),
    );
    setMessage(explain(result));
    setScreen('Done');
  }

  return (
    <view>
      <text>Countryard</text>
      <text bindtap={chooseImage}>
        {image ? `Image: ${image.path} (${formatSize(image.sizeBytes)})` : 'Choose image'}
      </text>
      <text bindtap={refreshDrives}>Refresh drives</text>
      {drives.length === 0 ? (
        <text>No removable drive detected.</text>
      ) : null}
      {drives.map((drive) => (
        <text
          key={drive.identifier}
          bindtap={() => setTarget(drive)}
        >
          {`${drive.name} (${formatSize(drive.sizeBytes)}) - ${drive.identifier}`}
        </text>
      ))}
      {screen === 'Idle' && image && target ? (
        <text bindtap={() => setScreen('Confirm')}>Continue</text>
      ) : null}
      {screen === 'Confirm' && target ? (
        <Confirm
          target={target}
          onCancel={() => setScreen('Idle')}
          onConfirm={start}
        />
      ) : null}
      {screen === 'Progress' ? (
        <text>{`Flashing: ${((bytes / image!.sizeBytes) * 100).toFixed(1)}%`}</text>
      ) : null}
      {message ? <text>{message}</text> : null}
    </view>
  );
}
