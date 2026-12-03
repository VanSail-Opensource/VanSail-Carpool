import { describe, expect, it } from 'vitest'
import { installObjectHasOwn } from './objectHasOwn'

describe('legacy WebView own-property fallback', () => {
  it('handles inherited keys, symbols, primitives and null-prototype objects', () => {
    const host = {} as Pick<ObjectConstructor, 'hasOwn'>
    installObjectHasOwn(host)
    const key = Symbol('test')
    const record = Object.assign(Object.create(null), { [key]: 1, hasOwnProperty: false })
    expect(host.hasOwn(record, key)).toBe(true)
    expect(host.hasOwn(record, 'toString')).toBe(false)
    expect(Reflect.apply(host.hasOwn, undefined, ['abc', 1])).toBe(true)
    expect(() => Reflect.apply(host.hasOwn, undefined, [null, key])).toThrow(TypeError)
    expect(Object.getOwnPropertyDescriptor(host, 'hasOwn')).toMatchObject({ configurable: true, enumerable: false, writable: true })
  })

  it('keeps a host implementation intact', () => {
    const native = Object.hasOwn
    const host = { hasOwn: native }
    installObjectHasOwn(host)
    expect(host.hasOwn).toBe(native)
  })
})
