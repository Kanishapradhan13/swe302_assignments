import React from 'react';
import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import ArticleList from './ArticleList';
import { createMockArticle } from '../test-utils';

// Mock child components
jest.mock('./ArticlePreview', () => {
  return function ArticlePreview({ article }) {
    return <div data-testid="article-preview">{article.title}</div>;
  };
});

jest.mock('./ListPagination', () => {
  return function ListPagination() {
    return <div data-testid="pagination">Pagination</div>;
  };
});

describe('ArticleList Component', () => {
  test('displays loading message when articles prop is undefined', () => {
    render(
      <BrowserRouter>
        <ArticleList />
      </BrowserRouter>
    );

    expect(screen.getByText('Loading...')).toBeInTheDocument();
  });

  test('displays "No articles are here" when articles array is empty', () => {
    render(
      <BrowserRouter>
        <ArticleList articles={[]} />
      </BrowserRouter>
    );

    expect(screen.getByText('No articles are here... yet.')).toBeInTheDocument();
  });

  test('renders articles when provided', () => {
    const mockArticles = [
      createMockArticle({ slug: 'article-1', title: 'Test Article 1' }),
      createMockArticle({ slug: 'article-2', title: 'Test Article 2' }),
      createMockArticle({ slug: 'article-3', title: 'Test Article 3' }),
    ];

    render(
      <BrowserRouter>
        <ArticleList articles={mockArticles} />
      </BrowserRouter>
    );

    expect(screen.getByText('Test Article 1')).toBeInTheDocument();
    expect(screen.getByText('Test Article 2')).toBeInTheDocument();
    expect(screen.getByText('Test Article 3')).toBeInTheDocument();
    expect(screen.getAllByTestId('article-preview')).toHaveLength(3);
  });

  test('renders pagination when articlesCount > 10', () => {
    const mockArticles = [createMockArticle()];

    render(
      <BrowserRouter>
        <ArticleList
          articles={mockArticles}
          articlesCount={25}
          currentPage={0}
        />
      </BrowserRouter>
    );

    expect(screen.getByTestId('pagination')).toBeInTheDocument();
  });
});
