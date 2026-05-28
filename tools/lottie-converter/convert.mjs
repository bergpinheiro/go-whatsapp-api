#!/usr/bin/env node
/**
 * Convert WhatsApp Lottie stickers (application/was ZIP) to animated WebP.
 * Reads ZIP bytes from stdin, writes WebP bytes to stdout.
 * Ported from WAHA lottie-converter.ts (devlikeapro/waha@4ff1c01).
 */

import { createCanvas, Canvas } from '@napi-rs/canvas';
import { DotLottie } from '@lottiefiles/dotlottie-web';
import sharp from 'sharp';
import AdmZip from 'adm-zip';
import webpmux from 'node-webpmux';
import { readFileSync } from 'node:fs';

const { Image: WebpImage } = webpmux;

const globalAny = globalThis;
if (!globalAny.HTMLCanvasElement) {
  globalAny.HTMLCanvasElement = Canvas;
}

class LottieConvertError extends Error {
  constructor(message, options) {
    super(message);
    this.name = 'LottieConvertError';
    if (options?.cause !== undefined) {
      this.cause = options.cause;
    }
  }
}

const STICKER_SIZE = 256;
const envDelayMs = parseInt(process.env.LOTTIE_DEFAULT_DELAY_MS ?? '', 10);
const DEFAULT_DELAY_MS = envDelayMs > 0 ? envDelayMs : 100;

function isZipBuffer(buffer) {
  return (
    buffer.length >= 4 &&
    buffer[0] === 0x50 &&
    buffer[1] === 0x4b &&
    buffer[2] === 0x03 &&
    buffer[3] === 0x04
  );
}

function extractAnimationJson(zipBuffer) {
  const zip = new AdmZip(zipBuffer);
  const entry =
    zip.getEntry('animation/animation.json') ??
    zip
      .getEntries()
      .find((e) => e.entryName.endsWith('.json'));
  if (!entry) {
    return null;
  }
  return zip.readAsText(entry);
}

export async function convertLottieZipToWebp(zipBuffer) {
  if (!isZipBuffer(zipBuffer)) {
    throw new LottieConvertError('Lottie buffer is not a valid ZIP');
  }

  let animationJson;
  try {
    animationJson = extractAnimationJson(zipBuffer);
  } catch (err) {
    throw new LottieConvertError(`Failed to unzip Lottie file: ${err}`, {
      cause: err,
    });
  }

  if (!animationJson) {
    throw new LottieConvertError('Lottie ZIP has no animation.json entry');
  }

  let animationData;
  try {
    animationData = JSON.parse(animationJson);
  } catch (err) {
    throw new LottieConvertError(
      `Lottie animation.json is not valid JSON: ${err}`,
      { cause: err },
    );
  }

  return renderLottieToWebp(animationData);
}

function renderLottieToWebp(animationData) {
  return new Promise((resolve, reject) => {
    let settled = false;

    function finish(result) {
      if (settled) return;
      settled = true;
      resolve(result);
    }

    function fail(reason) {
      if (settled) return;
      settled = true;
      reject(
        reason instanceof LottieConvertError
          ? reason
          : new LottieConvertError(String(reason), { cause: reason }),
      );
    }

    let canvas;
    let dotLottie;

    try {
      canvas = createCanvas(STICKER_SIZE, STICKER_SIZE);
    } catch (err) {
      return fail(err);
    }

    try {
      dotLottie = new DotLottie({
        loop: false,
        useFrameInterpolation: false,
        autoplay: false,
        canvas,
        data: animationData,
        renderConfig: {
          autoResize: false,
          devicePixelRatio: 1,
          freezeOnOffscreen: false,
        },
      });
    } catch (err) {
      return fail(err);
    }

    function onLoad() {
      if (settled) return;

      const totalFrames = dotLottie.totalFrames;
      const duration = dotLottie.duration;
      let delayMs;
      let framePixels;

      try {
        if (totalFrames <= 0) {
          throw new Error(
            `Animation has no frames (totalFrames=${totalFrames})`,
          );
        }

        let rawDelayMs = DEFAULT_DELAY_MS;
        if (duration > 0 && Number.isFinite(duration)) {
          const fps = totalFrames / duration;
          const computed = Math.round(1000 / fps);
          if (computed > 0 && Number.isFinite(computed)) {
            rawDelayMs = computed;
          }
        }

        delayMs = Math.max(30, rawDelayMs);
        const frameStep = delayMs / rawDelayMs;

        const ctx = canvas.getContext('2d');
        if (!ctx) {
          throw new Error('canvas.getContext("2d") returned null');
        }

        framePixels = [];
        for (let t = 0; t < totalFrames; t += frameStep) {
          if (t > 0) {
            dotLottie.setFrame(t);
          }
          framePixels.push(
            Buffer.from(
              ctx.getImageData(0, 0, STICKER_SIZE, STICKER_SIZE).data,
            ),
          );
        }
      } catch (err) {
        dotLottie.destroy();
        fail(err);
        return;
      }

      dotLottie.destroy();

      if (framePixels.length === 1) {
        sharp(framePixels[0], {
          raw: { width: STICKER_SIZE, height: STICKER_SIZE, channels: 4 },
        })
          .webp({ quality: 80, effort: 3 })
          .toBuffer()
          .then(finish)
          .catch(fail);
        return;
      }

      Promise.all(
        framePixels.map((px) =>
          sharp(px, {
            raw: { width: STICKER_SIZE, height: STICKER_SIZE, channels: 4 },
          })
            .webp({ quality: 80, effort: 3 })
            .toBuffer(),
        ),
      )
        .then((webpFrames) =>
          Promise.all(
            webpFrames.map((buf) =>
              WebpImage.generateFrame({
                buffer: buf,
                delay: delayMs,
                x: 0,
                y: 0,
                blend: false,
                dispose: true,
              }),
            ),
          ),
        )
        .then((frames) =>
          WebpImage.save(null, {
            width: STICKER_SIZE,
            height: STICKER_SIZE,
            bgColor: [0, 0, 0, 0],
            loops: 0,
            frames,
          }),
        )
        .then(finish)
        .catch(fail);
    }

    function onLoadError(payload) {
      if (settled) return;
      dotLottie.destroy();
      fail(
        new LottieConvertError(
          `DotLottie failed to load animation: ${
            payload?.error ?? 'unknown error'
          }`,
          { cause: payload?.error },
        ),
      );
    }

    dotLottie.addEventListener('load', onLoad);
    dotLottie.addEventListener('loadError', onLoadError);
  });
}

async function main() {
  const inputPath = process.argv[2];
  let zipBuffer;
  if (inputPath) {
    zipBuffer = readFileSync(inputPath);
  } else {
    const chunks = [];
    for await (const chunk of process.stdin) {
      chunks.push(chunk);
    }
    zipBuffer = Buffer.concat(chunks);
  }

  if (!zipBuffer.length) {
    console.error('empty input');
    process.exit(1);
  }

  try {
    const webp = await convertLottieZipToWebp(zipBuffer);
    process.stdout.write(webp);
  } catch (err) {
    console.error(err instanceof Error ? err.message : String(err));
    process.exit(1);
  }
}

main();
