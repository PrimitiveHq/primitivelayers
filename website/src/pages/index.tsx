import type {ReactNode} from 'react';
import clsx from 'clsx';
import Link from '@docusaurus/Link';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import Layout from '@theme/Layout';
import Heading from '@theme/Heading';
import CodeBlock from '@theme/CodeBlock';

import styles from './index.module.css';

const compositionExample = `{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "config": { "columns": 3 },
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "config": { "metric": "revenue", "format": "currency" }
        },
        {
          "slot": "default",
          "primitive": "metric-card",
          "config": { "metric": "users", "format": "number" }
        },
        {
          "slot": "default",
          "primitive": "timeseries-chart",
          "config": { "metrics": ["revenue"], "range": "7d" }
        }
      ]
    },
    "data_pipes": []
  }
}`;

const features = [
  {
    emoji: '🔍',
    title: 'Discovery Protocol',
    description:
      'Standards-based /.well-known/ endpoints let any AI agent discover available primitives, schemas, and constraints automatically.',
  },
  {
    emoji: '🧩',
    title: 'Composition Engine',
    description:
      'Validate compositions against schemas, layout constraints, instance limits, conflict rules, and data pipes — before anything renders.',
  },
  {
    emoji: '🤖',
    title: 'AI-Native',
    description:
      'MCP bridge exposes primitives as tools for Claude, GPT, and Gemini. Agents compose safe, validated interfaces by querying what\'s available.',
  },
  {
    emoji: '📦',
    title: 'TypeScript SDK',
    description:
      'Type-safe builder API with Schema, Constraint, Intent, and Port builders. Define and validate primitives in any JavaScript runtime.',
  },
  {
    emoji: '🔄',
    title: 'Version Safety',
    description:
      'Automated breaking-change detection compares primitive versions for removed properties, type changes, and new required fields.',
  },
  {
    emoji: '⚡',
    title: 'CLI Tooling',
    description:
      'pl init, pl validate, pl serve — scaffold projects, validate definitions, and run local discovery servers in seconds.',
  },
];

function HomepageHeader() {
  const {siteConfig} = useDocusaurusContext();
  return (
    <header className={clsx('hero', styles.heroBanner)}>
      <div className="container">
        <Heading as="h1" className={styles.heroTitle}>
          {siteConfig.title}
        </Heading>
        <p className={styles.heroSubtitle}>
          Define atomic UI, logic, and data primitives with schemas and constraints.
          <br />
          Let AI agents safely compose interfaces via a standards-based discovery protocol.
        </p>
        <div className={styles.installBlock}>
          <code className={styles.installCode}>
            git clone https://github.com/primitivelayers/primitivelayers.git &amp;&amp; cd primitivelayers &amp;&amp; make build-all
          </code>
        </div>
        <div className={styles.buttons}>
          <Link
            className="button button--primary button--lg"
            to="/docs/getting-started">
            Get Started
          </Link>
          <Link
            className="button button--outline button--lg"
            to="/docs"
            style={{marginLeft: '1rem'}}>
            Read the Docs
          </Link>
          <Link
            className="button button--outline button--lg"
            href="https://github.com/primitivelayers/primitivelayers"
            style={{marginLeft: '1rem'}}>
            GitHub ↗
          </Link>
        </div>
      </div>
    </header>
  );
}

function FeatureGrid() {
  return (
    <section className={styles.features}>
      <div className="container">
        <div className="row">
          {features.map((feature, idx) => (
            <div key={idx} className={clsx('col col--4')} style={{marginBottom: '2rem'}}>
              <div className={styles.featureCard}>
                <div className={styles.featureEmoji}>{feature.emoji}</div>
                <Heading as="h3">{feature.title}</Heading>
                <p>{feature.description}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

function CompositionDemo() {
  return (
    <section className={styles.demoSection}>
      <div className="container">
        <div className="row">
          <div className="col col--6">
            <Heading as="h2">Validate compositions with a single API call</Heading>
            <p>
              Define primitives with schemas and constraints. Compose them into trees.
              The engine validates everything — placement rules, instance limits, data pipe
              connections, and config schemas — returning structured errors with suggestions.
            </p>
            <div style={{marginTop: '1.5rem'}}>
              <code className={styles.curlExample}>
                curl -X POST http://localhost:8080/.well-known/primitivelayers/compose/validate \{'\n'}
                {'  '}-H "Content-Type: application/json" \{'\n'}
                {'  '}-d @composition.json
              </code>
            </div>
          </div>
          <div className="col col--6">
            <CodeBlock language="json" title="composition.json">
              {compositionExample}
            </CodeBlock>
          </div>
        </div>
      </div>
    </section>
  );
}

function Badges() {
  return (
    <section className={styles.badges}>
      <div className="container" style={{textAlign: 'center'}}>
        <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go" alt="Go 1.23" style={{marginRight: 8}} />
        <img src="https://img.shields.io/badge/TypeScript-SDK-3178C6?logo=typescript" alt="TypeScript SDK" style={{marginRight: 8}} />
        <img src="https://img.shields.io/badge/License-MIT-green.svg" alt="MIT License" style={{marginRight: 8}} />
        <img src="https://img.shields.io/badge/Protocol-v1.0.0-blue" alt="Protocol v1.0.0" />
      </div>
    </section>
  );
}

export default function Home(): ReactNode {
  return (
    <Layout
      title="Composable primitives for AI agents"
      description="Define atomic UI, logic, and data primitives with schemas and constraints. Let AI agents safely compose interfaces via a standards-based discovery protocol.">
      <HomepageHeader />
      <Badges />
      <FeatureGrid />
      <CompositionDemo />
    </Layout>
  );
}
