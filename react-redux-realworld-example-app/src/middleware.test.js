import { promiseMiddleware, localStorageMiddleware } from './middleware';
import { LOGIN, REGISTER, LOGOUT, ASYNC_START, ASYNC_END } from './constants/actionTypes';
import agent from './agent';

// Mock agent
jest.mock('./agent', () => ({
  setToken: jest.fn(),
}));

// Mock console.log to avoid cluttering test output
global.console = {
  ...console,
  log: jest.fn(),
};

describe('localStorageMiddleware', () => {
  let store;
  let next;

  beforeEach(() => {
    store = {
      getState: jest.fn(() => ({})),
      dispatch: jest.fn(),
    };
    next = jest.fn();

    // Clear localStorage mock before each test
    localStorage.setItem.mockClear();
    agent.setToken.mockClear();
  });

  test('should save token to localStorage on LOGIN', () => {
    const action = {
      type: LOGIN,
      payload: {
        user: {
          email: 'test@test.com',
          username: 'testuser',
          token: 'test-jwt-token',
        },
      },
      error: false,
    };

    localStorageMiddleware(store)(next)(action);

    expect(localStorage.setItem).toHaveBeenCalledWith('jwt', 'test-jwt-token');
    expect(agent.setToken).toHaveBeenCalledWith('test-jwt-token');
    expect(next).toHaveBeenCalledWith(action);
  });

  test('should save token to localStorage on REGISTER', () => {
    const action = {
      type: REGISTER,
      payload: {
        user: {
          email: 'newuser@test.com',
          username: 'newuser',
          token: 'new-jwt-token',
        },
      },
      error: false,
    };

    localStorageMiddleware(store)(next)(action);

    expect(localStorage.setItem).toHaveBeenCalledWith('jwt', 'new-jwt-token');
    expect(agent.setToken).toHaveBeenCalledWith('new-jwt-token');
    expect(next).toHaveBeenCalledWith(action);
  });

  test('should remove token from localStorage on LOGOUT', () => {
    const action = {
      type: LOGOUT,
    };

    localStorageMiddleware(store)(next)(action);

    expect(localStorage.setItem).toHaveBeenCalledWith('jwt', '');
    expect(agent.setToken).toHaveBeenCalledWith(null);
    expect(next).toHaveBeenCalledWith(action);
  });

  test('should not save token on LOGIN with error', () => {
    const action = {
      type: LOGIN,
      payload: {
        errors: { 'email or password': ['is invalid'] },
      },
      error: true,
    };

    localStorageMiddleware(store)(next)(action);

    expect(localStorage.setItem).not.toHaveBeenCalled();
    expect(agent.setToken).not.toHaveBeenCalled();
    expect(next).toHaveBeenCalledWith(action);
  });
});

describe('promiseMiddleware', () => {
  let store;
  let next;

  beforeEach(() => {
    store = {
      getState: jest.fn(() => ({ viewChangeCounter: 1 })),
      dispatch: jest.fn(),
    };
    next = jest.fn();
  });

  test('should pass non-promise actions to next', () => {
    const action = {
      type: 'SOME_ACTION',
      payload: { data: 'test' },
    };

    promiseMiddleware(store)(next)(action);

    expect(next).toHaveBeenCalledWith(action);
    expect(store.dispatch).not.toHaveBeenCalled();
  });

  test('should handle promise resolution in promiseMiddleware', async () => {
    const resolvedData = { user: { username: 'testuser' } };
    const promise = Promise.resolve(resolvedData);

    const action = {
      type: LOGIN,
      payload: promise,
    };

    promiseMiddleware(store)(next)(action);

    // Wait for promise to resolve
    await promise;

    // Small delay to allow promise handlers to execute
    await new Promise(resolve => setTimeout(resolve, 10));

    expect(store.dispatch).toHaveBeenCalledWith({
      type: ASYNC_START,
      subtype: LOGIN,
    });

    expect(store.dispatch).toHaveBeenCalledWith({
      type: ASYNC_END,
      promise: resolvedData,
    });

    expect(store.dispatch).toHaveBeenCalledWith({
      type: LOGIN,
      payload: resolvedData,
    });
  });

  test('should handle promise rejection in promiseMiddleware', async () => {
    const errorResponse = {
      response: {
        body: { errors: { 'email or password': ['is invalid'] } },
      },
    };
    const promise = Promise.reject(errorResponse);

    const action = {
      type: LOGIN,
      payload: promise,
    };

    promiseMiddleware(store)(next)(action);

    // Wait for promise to reject
    try {
      await promise;
    } catch (e) {
      // Expected to reject
    }

    // Small delay to allow promise handlers to execute
    await new Promise(resolve => setTimeout(resolve, 10));

    expect(store.dispatch).toHaveBeenCalledWith({
      type: ASYNC_START,
      subtype: LOGIN,
    });

    expect(store.dispatch).toHaveBeenCalledWith({
      type: ASYNC_END,
      promise: errorResponse.response.body,
    });

    expect(store.dispatch).toHaveBeenCalledWith(
      expect.objectContaining({
        type: LOGIN,
        error: true,
        payload: errorResponse.response.body,
      })
    );
  });

  test('should skip tracking if viewChangeCounter changes', async () => {
    let counter = 1;
    store.getState = jest.fn(() => ({ viewChangeCounter: counter }));

    const resolvedData = { user: { username: 'testuser' } };
    const promise = Promise.resolve(resolvedData);

    const action = {
      type: LOGIN,
      payload: promise,
    };

    promiseMiddleware(store)(next)(action);

    // Change the counter before promise resolves
    counter = 2;

    await promise;
    await new Promise(resolve => setTimeout(resolve, 10));

    // Should dispatch ASYNC_START but not the resolved action
    expect(store.dispatch).toHaveBeenCalledWith({
      type: ASYNC_START,
      subtype: LOGIN,
    });

    // Should not dispatch the resolved action because view changed
    const dispatchCalls = store.dispatch.mock.calls;
    const hasResolvedAction = dispatchCalls.some(
      call => call[0].type === LOGIN && call[0].payload === resolvedData
    );
    expect(hasResolvedAction).toBe(false);
  });
});
