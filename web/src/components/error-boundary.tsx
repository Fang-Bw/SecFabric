import { Component, type ReactNode } from 'react';
import i18n from '../lib/i18n';
import { Button } from './ui/button';

interface State {
  hasError: boolean;
}

export class ErrorBoundary extends Component<{ children: ReactNode }, State> {
  state: State = { hasError: false };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  render() {
    if (!this.state.hasError) {
      return this.props.children;
    }
    return (
      <main className="panel empty-state" role="alert">
        <h2>{i18n.t('common.error')}</h2>
        <div className="actions">
          <Button
            type="button"
            variant="outline"
            onClick={() => this.setState({ hasError: false })}
          >
            {i18n.t('common.retry')}
          </Button>
        </div>
      </main>
    );
  }
}
