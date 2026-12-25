import type { Job, Result } from '../app/model';

export async function run(
  job: Job,
  onProgress: (bytesWritten: number) => void,
): Promise<Result> {
  if (job.state !== 'AwaitingConfirmation') {
    return { state: 'Failed', message: 'This flash was not confirmed', targetUnusable: false };
  }
  if (!job.image.isohybridValid || job.image.sizeBytes <= 0) {
    return { state: 'Failed', message: 'The image is not a valid isohybrid image', targetUnusable: false };
  }
  if (!job.target.isRemovable || !job.target.identifier) {
    return { state: 'Failed', message: 'No removable target was selected', targetUnusable: false };
  }
  if (job.target.sizeBytes < job.image.sizeBytes) {
    return {
      state: 'Failed',
      message: `The target is too small: ${job.target.sizeBytes} bytes available for a ${job.image.sizeBytes} byte image`,
      targetUnusable: false,
    };
  }

  try {
    await NativeFlash.writeImage(
      job.image.path,
      job.target.identifier,
      true,
      onProgress,
    );
    return {
      state: 'Succeeded',
      message: 'Flash complete. It is safe to remove the target.',
      targetUnusable: false,
    };
  } catch (err) {
    const text = err instanceof Error ? err.message : String(err);
    return {
      state: 'Failed',
      message: text ? `Writing to the target failed: ${text}` : 'Writing to the target failed',
      targetUnusable: true,
    };
  }
}
