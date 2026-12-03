// The signing library reads Object.hasOwn while its ES module initializes.
export function installObjectHasOwn(target: { hasOwn?: typeof Object.hasOwn }): void {
  if (typeof target.hasOwn === 'function') return
  const methods = {
    hasOwn(object: unknown, key: PropertyKey): boolean {
      if (object === null || object === undefined) throw new TypeError()
      return Object.prototype.hasOwnProperty.call(object, key)
    },
  }
  Object.defineProperty(target, 'hasOwn', {
    configurable: true,
    enumerable: false,
    writable: true,
    value: methods.hasOwn,
  })
}

installObjectHasOwn(Object)
