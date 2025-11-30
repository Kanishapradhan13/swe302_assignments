import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import Login from './Login';
import { renderWithProviders, createMockStore } from '../test-utils';
import { UPDATE_FIELD_AUTH, LOGIN } from '../constants/actionTypes';

// Mock agent
jest.mock('../agent', () => ({
  Auth: {
    login: jest.fn((email, password) => Promise.resolve({
      user: {
        email,
        username: 'testuser',
        token: 'jwt.token.here',
      },
    })),
  },
}));

// Mock ListErrors component
jest.mock('./ListErrors', () => {
  return function ListErrors({ errors }) {
    if (!errors) return null;
    return <div data-testid="error-list">{JSON.stringify(errors)}</div>;
  };
});

describe('Login Component', () => {
  test('renders login form with email and password fields', () => {
    const initialState = {
      auth: {
        email: '',
        password: '',
        errors: null,
        inProgress: false,
      },
    };

    renderWithProviders(<Login />, { initialState });

    expect(screen.getByText('Sign In')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Email')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Password')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /sign in/i })).toBeInTheDocument();
  });

  test('updates email field on input change', () => {
    const initialState = {
      auth: {
        email: '',
        password: '',
        errors: null,
        inProgress: false,
      },
    };

    const { store } = renderWithProviders(<Login />, { initialState });

    const emailInput = screen.getByPlaceholderText('Email');
    fireEvent.change(emailInput, { target: { value: 'test@test.com' } });

    const actions = store.getActions();
    expect(actions).toContainEqual({
      type: UPDATE_FIELD_AUTH,
      key: 'email',
      value: 'test@test.com',
    });
  });

  test('updates password field on input change', () => {
    const initialState = {
      auth: {
        email: '',
        password: '',
        errors: null,
        inProgress: false,
      },
    };

    const { store } = renderWithProviders(<Login />, { initialState });

    const passwordInput = screen.getByPlaceholderText('Password');
    fireEvent.change(passwordInput, { target: { value: 'mypassword123' } });

    const actions = store.getActions();
    expect(actions).toContainEqual({
      type: UPDATE_FIELD_AUTH,
      key: 'password',
      value: 'mypassword123',
    });
  });

  test('displays error messages when errors exist', () => {
    const initialState = {
      auth: {
        email: 'test@test.com',
        password: '',
        errors: { 'email or password': ['is invalid'] },
        inProgress: false,
      },
    };

    renderWithProviders(<Login />, { initialState });

    expect(screen.getByTestId('error-list')).toBeInTheDocument();
  });

  test('renders link to registration page', () => {
    const initialState = {
      auth: {
        email: '',
        password: '',
        errors: null,
        inProgress: false,
      },
    };

    renderWithProviders(<Login />, { initialState });

    const registerLink = screen.getByText('Need an account?');
    expect(registerLink.closest('a')).toHaveAttribute('href', '/register');
  });

  test('disables submit button when inProgress is true', () => {
    const initialState = {
      auth: {
        email: 'test@test.com',
        password: 'password123',
        errors: null,
        inProgress: true,
      },
    };

    renderWithProviders(<Login />, { initialState });

    const submitButton = screen.getByRole('button', { name: /sign in/i });
    expect(submitButton).toBeDisabled();
  });
});
