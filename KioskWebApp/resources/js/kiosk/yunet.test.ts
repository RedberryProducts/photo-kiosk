import { describe, expect, it } from 'vite-plus/test';

import type { YuNetOutputs } from './yunet';
import { decodeYuNet, toYuNetInput, YUNET } from './yunet';

function emptyOutputs(): YuNetOutputs {
    const outputs: YuNetOutputs = {};
    for (const stride of YUNET.strides) {
        const cells = (YUNET.size / stride) ** 2;
        outputs[`cls_${stride}`] = new Float32Array(cells);
        outputs[`obj_${stride}`] = new Float32Array(cells);
        outputs[`bbox_${stride}`] = new Float32Array(cells * 4);
    }
    return outputs;
}

function face(outputs: YuNetOutputs, stride: number, row: number, col: number, score: number, bbox: number[]) {
    const index = row * (YUNET.size / stride) + col;
    outputs[`cls_${stride}`][index] = score;
    outputs[`obj_${stride}`][index] = score;
    outputs[`bbox_${stride}`].set(bbox, index * 4);
}

describe('decodeYuNet', () => {
    it('decodes a cell into a face box', () => {
        const outputs = emptyOutputs();
        face(outputs, 8, 2, 3, 0.9, [0.5, 0.5, Math.log(2), Math.log(2)]);
        const [box] = decodeYuNet(outputs);
        expect(box.x).toBeCloseTo(20);
        expect(box.y).toBeCloseTo(12);
        expect(box.width).toBeCloseTo(16);
        expect(box.height).toBeCloseTo(16);
    });

    it('scores a cell by the root of class and objectness', () => {
        const outputs = emptyOutputs();
        const index = 0;
        outputs.cls_32[index] = 0.81;
        outputs.obj_32[index] = 1;
        expect(decodeYuNet(outputs, 0.85)).toHaveLength(1);
        expect(decodeYuNet(outputs, 0.95)).toHaveLength(0);
    });

    it('drops cells below the score threshold', () => {
        const outputs = emptyOutputs();
        face(outputs, 16, 5, 5, 0.3, [0, 0, 0, 0]);
        expect(decodeYuNet(outputs)).toEqual([]);
    });

    it('keeps one box when several cells see the same face', () => {
        const outputs = emptyOutputs();
        face(outputs, 8, 10, 10, 0.95, [0, 0, Math.log(4), Math.log(4)]);
        face(outputs, 8, 10, 11, 0.85, [-0.2, 0, Math.log(4), Math.log(4)]);
        face(outputs, 8, 40, 40, 0.9, [0, 0, Math.log(4), Math.log(4)]);
        const boxes = decodeYuNet(outputs);
        expect(boxes).toHaveLength(2);
        expect(boxes.map(({ x }) => Math.round(x))).toEqual([64, 304]);
    });
});

describe('toYuNetInput', () => {
    it('writes planar BGR values and pads the rest with zeros', () => {
        const rgba = new Uint8ClampedArray([10, 20, 30, 255, 40, 50, 60, 255]);
        const input = toYuNetInput(rgba, 2, 1);
        const plane = YUNET.size * YUNET.size;
        expect(input).toHaveLength(3 * plane);
        expect([input[0], input[plane], input[2 * plane]]).toEqual([30, 20, 10]);
        expect([input[1], input[plane + 1], input[2 * plane + 1]]).toEqual([60, 50, 40]);
        expect(input[YUNET.size]).toBe(0);
    });
});
