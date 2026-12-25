import type { Drive } from '../app/model';

export async function list(): Promise<Drive[]> {
  const drives = await NativeFlash.listDrives();
  return drives.filter((drive) => drive.isRemovable);
}
