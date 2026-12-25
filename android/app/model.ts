export interface Image {
  path: string;
  sizeBytes: number;
  isohybridValid: boolean;
}

export interface Drive {
  identifier: string;
  name: string;
  sizeBytes: number;
  isRemovable: boolean;
}

export type JobState =
  | 'AwaitingConfirmation'
  | 'InProgress'
  | 'Succeeded'
  | 'Failed';

export interface Job {
  image: Image;
  target: Drive;
  state: JobState;
  bytesWritten: number;
  totalBytes: number;
}

export interface Result {
  state: JobState;
  message: string;
  targetUnusable: boolean;
}

export interface NativeBridge {
  pickImage(): Promise<string>;
  readBytes(path: string, offset: number, length: number): Promise<number[]>;
  fileSize(path: string): Promise<number>;
  listDrives(): Promise<Drive[]>;
  writeImage(
    path: string,
    identifier: string,
    confirmed: boolean,
    onProgress: (bytesWritten: number) => void,
  ): Promise<void>;
}

declare global {
  var NativeFlash: NativeBridge;
}

export function formatSize(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB'];
  let value = bytes;
  let index = 0;
  while (value >= 1024 && index + 1 < units.length) {
    value /= 1024;
    index += 1;
  }
  return `${value.toFixed(1)} ${units[index]}`;
}
