import type { Image } from '../app/model';

const ISO_SIGNATURE_OFFSET = 0x8001;

export async function validate(path: string): Promise<Image> {
  const sizeBytes = await NativeFlash.fileSize(path);
  if (sizeBytes <= 0) {
    throw new Error('The selected image is empty');
  }

  const mbr = await NativeFlash.readBytes(path, 0, 512);
  if (mbr[510] !== 0x55 || mbr[511] !== 0xaa) {
    throw new Error(
      'This image is not a supported isohybrid image (missing master boot record)',
    );
  }

  const iso = await NativeFlash.readBytes(path, ISO_SIGNATURE_OFFSET, 5);
  if (String.fromCharCode(...iso) !== 'CD001') {
    throw new Error(
      'This image is not a supported isohybrid image (missing ISO 9660 signature)',
    );
  }

  return { path, sizeBytes, isohybridValid: true };
}
