import React from 'react';
import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import Header from './Header';
import { createMockUser } from '../test-utils';

describe('Header Component', () => {
  test('displays guest navigation when not logged in', () => {
    render(
      <BrowserRouter>
        <Header appName="Conduit" currentUser={null} />
      </BrowserRouter>
    );

    expect(screen.getByText('conduit')).toBeInTheDocument();
    expect(screen.getByText('Sign in')).toBeInTheDocument();
    expect(screen.getByText('Sign up')).toBeInTheDocument();
    expect(screen.queryByText('New Post')).not.toBeInTheDocument();
    expect(screen.queryByText('Settings')).not.toBeInTheDocument();
  });

  test('displays logged-in navigation when user exists', () => {
    const mockUser = createMockUser({ username: 'johndoe' });

    render(
      <BrowserRouter>
        <Header appName="Conduit" currentUser={mockUser} />
      </BrowserRouter>
    );

    expect(screen.getByText('conduit')).toBeInTheDocument();
    expect(screen.getByText(/New Post/)).toBeInTheDocument();
    expect(screen.getByText(/Settings/)).toBeInTheDocument();
    expect(screen.getByText('johndoe')).toBeInTheDocument();
    expect(screen.queryByText('Sign in')).not.toBeInTheDocument();
    expect(screen.queryByText('Sign up')).not.toBeInTheDocument();
  });

  test('displays user profile link with correct username', () => {
    const mockUser = createMockUser({ username: 'testuser123' });

    render(
      <BrowserRouter>
        <Header appName="Conduit" currentUser={mockUser} />
      </BrowserRouter>
    );

    const profileLink = screen.getByText('testuser123').closest('a');
    expect(profileLink).toHaveAttribute('href', '/@testuser123');
  });
});
