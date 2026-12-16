/** @type {import('jest').Config} */
module.exports = {
  preset: 'jest-expo',
  roots: ['<rootDir>/src'],
  testTimeout: 20_000,
  moduleNameMapper: { '^@/(.*)$': '<rootDir>/src/$1' },
};
