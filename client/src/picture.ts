// A photo is made small here, before it is sent. That also turns the HEIC of an
// iPhone into JPEG, because Safari can read it, and leaves out everything else in
// the file, such as the place where it was taken.

/** What the server and the proxy in front of it take at most. */
export const maxBytes = 1_000_000;

// Smaller and coarser, until it fits. The first nearly always does.
const attempts = [[1600, .82], [1600, .7], [1280, .7], [1024, .6]] as const;

/** The size of a picture with its longest side brought down to max. */
export function fit(width: number, height: number, max: number): [number, number] {
  const scale = Math.min(1, max / Math.max(width, height));
  return [Math.max(1, Math.round(width * scale)), Math.max(1, Math.round(height * scale))];
}

/** The photo as a JPEG to send. Fails when the browser can't read the file. */
export async function prepare(file: Blob): Promise<Blob> {
  const url = URL.createObjectURL(file);
  try {
    const image = new Image();
    image.src = url;
    await image.decode();
    for (const [max, quality] of attempts) {
      const canvas = document.createElement("canvas");
      [canvas.width, canvas.height] = fit(image.naturalWidth, image.naturalHeight, max);
      const context = canvas.getContext("2d")!;
      context.fillStyle = "#fff"; // under what is see-through: JPEG can't be
      context.fillRect(0, 0, canvas.width, canvas.height);
      context.drawImage(image, 0, 0, canvas.width, canvas.height);
      const jpeg = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", quality));
      canvas.width = 0; // Safari holds on to the memory otherwise
      if (jpeg && jpeg.size <= maxBytes) return jpeg;
    }
    throw new Error("picture stays too large");
  } finally {
    URL.revokeObjectURL(url);
  }
}
