import authReducer from './auth';
import {
  LOGIN,
  REGISTER,
  LOGIN_PAGE_UNLOADED,
  REGISTER_PAGE_UNLOADED,
  ASYNC_START,
  UPDATE_FIELD_AUTH,
} from '../constants/actionTypes';

describe('auth reducer', () => {
  test('should return initial state', () => {
    expect(authReducer(undefined, {})).toEqual({});
  });

  test('should handle LOGIN with user data', () => {
    const initialState = { email: 'test@test.com', password: 'pass', inProgress: true };
    const action = {
      type: LOGIN,
      payload: { user: { email: 'test@test.com', token: 'jwt-token', username: 'testuser' } },
      error: false,
    };

    const newState = authReducer(initialState, action);

    expect(newState.inProgress).toBe(false);
    expect(newState.errors).toBe(null);
  });

  test('should handle LOGIN with errors', () => {
    const initialState = { email: 'test@test.com', password: 'pass', inProgress: true };
    const action = {
      type: LOGIN,
      payload: { errors: { 'email or password': ['is invalid'] } },
      error: true,
    };

    const newState = authReducer(initialState, action);

    expect(newState.inProgress).toBe(false);
    expect(newState.errors).toEqual({ 'email or password': ['is invalid'] });
  });

  test('should handle REGISTER with user data', () => {
    const initialState = { username: 'testuser', email: 'test@test.com', password: 'pass' };
    const action = {
      type: REGISTER,
      payload: { user: { email: 'test@test.com', token: 'jwt-token', username: 'testuser' } },
      error: false,
    };

    const newState = authReducer(initialState, action);

    expect(newState.inProgress).toBe(false);
    expect(newState.errors).toBe(null);
  });

  test('should handle LOGIN_PAGE_UNLOADED and clear state', () => {
    const initialState = {
      email: 'test@test.com',
      password: 'password',
      inProgress: false,
      errors: null,
    };

    const newState = authReducer(initialState, { type: LOGIN_PAGE_UNLOADED });

    expect(newState).toEqual({});
  });

  test('should handle REGISTER_PAGE_UNLOADED and clear state', () => {
    const initialState = {
      username: 'testuser',
      email: 'test@test.com',
      password: 'password',
    };

    const newState = authReducer(initialState, { type: REGISTER_PAGE_UNLOADED });

    expect(newState).toEqual({});
  });

  test('should handle ASYNC_START for LOGIN', () => {
    const initialState = { email: 'test@test.com', password: 'password' };
    const action = {
      type: ASYNC_START,
      subtype: LOGIN,
    };

    const newState = authReducer(initialState, action);

    expect(newState.inProgress).toBe(true);
  });

  test('should handle ASYNC_START for REGISTER', () => {
    const initialState = { username: 'testuser', email: 'test@test.com' };
    const action = {
      type: ASYNC_START,
      subtype: REGISTER,
    };

    const newState = authReducer(initialState, action);

    expect(newState.inProgress).toBe(true);
  });

  test('should handle UPDATE_FIELD_AUTH for email', () => {
    const initialState = { email: '', password: '' };
    const action = {
      type: UPDATE_FIELD_AUTH,
      key: 'email',
      value: 'newemail@test.com',
    };

    const newState = authReducer(initialState, action);

    expect(newState.email).toBe('newemail@test.com');
    expect(newState.password).toBe('');
  });

  test('should handle UPDATE_FIELD_AUTH for password', () => {
    const initialState = { email: 'test@test.com', password: '' };
    const action = {
      type: UPDATE_FIELD_AUTH,
      key: 'password',
      value: 'newpassword123',
    };

    const newState = authReducer(initialState, action);

    expect(newState.email).toBe('test@test.com');
    expect(newState.password).toBe('newpassword123');
  });
});
