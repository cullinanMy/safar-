/**
 * Telefon kamerasi rasmi 3–8 MB bo'ladi. Yuborishdan oldin uzun tomoni 1600px gacha
 * kichraytirib JPEG qilamiz (~0.2–0.4 MB): tez yuklanadi, hujjat matni o'qiladi.
 */
export async function compressImage(file: File, maxSide = 1600, quality = 0.82): Promise<Blob> {
  if (!file.type.startsWith('image/')) throw new Error('not an image')
  const bitmap = await loadBitmap(file)
  const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height))
  const w = Math.round(bitmap.width * scale)
  const h = Math.round(bitmap.height * scale)
  const canvas = document.createElement('canvas')
  canvas.width = w
  canvas.height = h
  const ctx = canvas.getContext('2d')
  if (!ctx) return file
  ctx.drawImage(bitmap, 0, 0, w, h)
  if ('close' in bitmap) bitmap.close()
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality))
  // siqish ishlamasa (eski WebView) — asl fayl, backend 6 MB gacha qabul qiladi
  return blob ?? file
}

async function loadBitmap(file: File): Promise<ImageBitmap | HTMLImageElement> {
  if ('createImageBitmap' in window) {
    try {
      // EXIF bo'yicha aylantirish (telefonda yon tomonga yotib qolmasin)
      return await createImageBitmap(file, { imageOrientation: 'from-image' })
    } catch {
      /* pastdagi zaxira yo'l */
    }
  }
  const url = URL.createObjectURL(file)
  try {
    const img = new Image()
    img.src = url
    await img.decode()
    return img
  } finally {
    URL.revokeObjectURL(url)
  }
}
