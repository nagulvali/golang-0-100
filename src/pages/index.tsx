import type {ReactNode} from 'react';
import Link from '@docusaurus/Link';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import Layout from '@theme/Layout';
import Heading from '@theme/Heading';
import styles from './index.module.css';

const parts = [
  ['introduction', 'Introduction', 'Install Go, write your first program and meet the go command.'],
  ['basics', 'Basics', 'Types, control flow, slices, maps, structs, interfaces, errors and testing.'],
  ['advanced', 'Advanced', 'Generics, iterators, concurrency, modules and the standard library.'],
  ['pro', 'Pro', 'Memory, the garbage collector, the scheduler, performance and tooling.'],
  ['dsa', 'Data Structures and Algorithms', 'Core structures, techniques and interview practice in Go.'],
  ['backend-engineering', 'Backend Engineering', 'HTTP, REST, auth, gRPC, databases, messaging and deployment.'],
  ['design-patterns', 'Design Patterns', 'Go idioms, classic patterns the Go way, and architecture.'],
  ['system-design', 'System Design', 'Building blocks, distributed systems, reliability and case studies.'],
];

export default function Home(): ReactNode {
  const {siteConfig} = useDocusaurusContext();
  return (
    <Layout description={siteConfig.tagline}>
      <header className={styles.hero}>
        <div className="container">
          <Heading as="h1" className={styles.title}>
            Golang <span>0 → 100</span>
          </Heading>
          <p className={styles.tagline}>{siteConfig.tagline}</p>
          <div className={styles.actions}>
            <Link className="button button--primary button--lg" to="/docs/introduction">
              Start learning
            </Link>
            <Link
              className="button button--outline button--primary button--lg"
              to="/docs/introduction/welcome#2-learning-paths">
              Pick a learning path
            </Link>
          </div>
        </div>
      </header>
      <main className="container">
        <div className={styles.grid}>
          {parts.map(([slug, title, description], index) => (
            <Link key={slug} className={styles.card} to={`/docs/${slug}`}>
              <span className={styles.number}>{String(index).padStart(2, '0')}</span>
              <Heading as="h2">{title}</Heading>
              <p>{description}</p>
            </Link>
          ))}
        </div>
      </main>
    </Layout>
  );
}
