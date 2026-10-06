import Link from '@docusaurus/Link';
import Translate, {translate} from '@docusaurus/Translate';
import useBaseUrl from '@docusaurus/useBaseUrl';
import Layout from '@theme/Layout';
import type {ReactNode} from 'react';
import styles from './index.module.css';

interface Entry {
  title: ReactNode;
  body: ReactNode;
  to: string;
}

const entries: Entry[] = [
  {
    title: <Translate id="home.guide.title">Guide utilisateur</Translate>,
    body: (
      <Translate id="home.guide.body">
        Se connecter, gérer les membres, les rôles et les clés d'API, comprendre les permissions.
      </Translate>
    ),
    to: '/guide',
  },
  {
    title: <Translate id="home.dev.title">Documentation développeur</Translate>,
    body: (
      <Translate id="home.dev.body">
        Architecture, services, bibliothèques partagées, référence de l'API et guide de contribution (en anglais).
      </Translate>
    ),
    to: '/dev',
  },
  {
    title: <Translate id="home.api.title">Référence de l'API</Translate>,
    body: (
      <Translate id="home.api.body">
        Endpoints générés depuis les spécifications OpenAPI, classés par niveau d'accès.
      </Translate>
    ),
    to: '/dev/api',
  },
];

/** Landing page linking to the user guide and the developer documentation. */
export default function Home(): ReactNode {
  const logo = useBaseUrl('/img/logo-yellow.svg');
  return (
    <Layout
      title={translate({id: 'home.title', message: 'Accueil'})}
      description={translate({
        id: 'home.description',
        message: "Documentation de l'intranet de L'Atelier, makerspace de l'EPITA.",
      })}>
      <header className={styles.hero}>
        <div className="container">
          <img className={styles.logo} src={logo} alt="" />
          <h1 className={styles.title}>Atelier Intranet</h1>
          <p className={styles.lead}>
            <Translate id="home.lead">
              L'ERP de l'association : membres, permissions, inventaire, emprunts, événements, projets et
              trésorerie.
            </Translate>
          </p>
          <Link className="button button--primary button--lg" to="/guide/demarrage-rapide">
            <Translate id="home.cta">Démarrage rapide</Translate>
          </Link>
        </div>
      </header>
      <main className="container margin-vert--xl">
        <div className="row">
          {entries.map((e) => (
            <div key={e.to} className="col col--4 margin-bottom--lg">
              <Link to={e.to} className={styles.card}>
                <h2>{e.title}</h2>
                <p>{e.body}</p>
              </Link>
            </div>
          ))}
        </div>
      </main>
    </Layout>
  );
}
