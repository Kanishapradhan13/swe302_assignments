import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import ArticlePreview from './ArticlePreview';
import { renderWithProviders, createMockArticle, createMockStore } from '../test-utils';

// Mock agent
jest.mock('../agent', () => ({
  Articles: {
    favorite: jest.fn((slug) => Promise.resolve({ article: { slug } })),
    unfavorite: jest.fn((slug) => Promise.resolve({ article: { slug } })),
  },
}));

describe('ArticlePreview Component', () => {
  test('renders article title and description', () => {
    const mockArticle = createMockArticle({
      title: 'Test Article Title',
      description: 'This is a test description',
    });

    renderWithProviders(<ArticlePreview article={mockArticle} />);

    expect(screen.getByText('Test Article Title')).toBeInTheDocument();
    expect(screen.getByText('This is a test description')).toBeInTheDocument();
    expect(screen.getByText('Read more...')).toBeInTheDocument();
  });

  test('renders author username and date', () => {
    const mockArticle = createMockArticle({
      author: {
        username: 'johndoe',
        bio: 'Test bio',
        image: 'https://api.realworld.io/images/demo-avatar.png',
        following: false,
      },
      createdAt: '2025-01-15T00:00:00.000Z',
    });

    renderWithProviders(<ArticlePreview article={mockArticle} />);

    const authorLinks = screen.getAllByText('johndoe');
    expect(authorLinks).toHaveLength(1);
    expect(screen.getByText(/Wed Jan 15 2025/)).toBeInTheDocument();
  });

  test('renders tag list correctly', () => {
    const mockArticle = createMockArticle({
      tagList: ['javascript', 'react', 'testing'],
    });

    renderWithProviders(<ArticlePreview article={mockArticle} />);

    expect(screen.getByText('javascript')).toBeInTheDocument();
    expect(screen.getByText('react')).toBeInTheDocument();
    expect(screen.getByText('testing')).toBeInTheDocument();
  });

  test('displays favorites count and button', () => {
    const mockArticle = createMockArticle({
      favoritesCount: 42,
      favorited: false,
    });

    renderWithProviders(<ArticlePreview article={mockArticle} />);

    const favoriteButton = screen.getByRole('button');
    expect(favoriteButton).toBeInTheDocument();
    expect(favoriteButton).toHaveTextContent('42');
    expect(favoriteButton).toHaveClass('btn-outline-primary');
  });

  test('renders correct navigation links', () => {
    const mockArticle = createMockArticle({
      slug: 'my-test-article',
      author: {
        username: 'testauthor',
        bio: '',
        image: '',
        following: false,
      },
    });

    renderWithProviders(<ArticlePreview article={mockArticle} />);

    const articleLink = screen.getByRole('link', { name: /Test Article/i });
    expect(articleLink).toHaveAttribute('href', '/article/my-test-article');

    const authorLinks = screen.getAllByRole('link');
    const authorLink = authorLinks.find(link => link.getAttribute('href') === '/@testauthor');
    expect(authorLink).toBeInTheDocument();
  });

  test('favorite button dispatches action when clicked', () => {
    const mockArticle = createMockArticle({
      slug: 'test-article',
      favorited: false,
    });

    const { store } = renderWithProviders(<ArticlePreview article={mockArticle} />);

    const favoriteButton = screen.getByRole('button');
    fireEvent.click(favoriteButton);

    const actions = store.getActions();
    expect(actions).toHaveLength(1);
    expect(actions[0].type).toBe('ARTICLE_FAVORITED');
  });
});
