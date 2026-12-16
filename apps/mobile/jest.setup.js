// Reanimated 4 and Gesture Handler 3 need native runtimes; rows are driven
// through their accessibility actions in tests, so the swipe wrapper is inert.
jest.mock('react-native-gesture-handler/ReanimatedSwipeable', () => ({
  __esModule: true,
  default: ({ children }) => children,
}));
