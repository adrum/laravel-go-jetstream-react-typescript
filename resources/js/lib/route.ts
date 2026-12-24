/**
 * Laravel for Go has no Ziggy, so the application's named routes are listed
 * here. route() builds a route's URL the way Ziggy's route() does, and
 * route().current() reports which route the browser is on.
 */
const routes = {
  home: '/',
  dashboard: '/dashboard',
  login: '/login',
  'login.store': '/login',
  logout: '/logout',
  register: '/register',
  'register.store': '/register',
  'password.request': '/forgot-password',
  'password.email': '/forgot-password',
  'password.reset': '/reset-password/{token}',
  'password.update': '/reset-password',
  'password.confirm': '/user/confirm-password',
  'password.confirm.store': '/user/confirm-password',
  'password.confirmation': '/user/confirmed-password-status',
  'verification.notice': '/email/verify',
  'verification.send': '/email/verification-notification',
  'two-factor.login': '/two-factor-challenge',
  'two-factor.login.store': '/two-factor-challenge',
  'two-factor.enable': '/user/two-factor-authentication',
  'two-factor.disable': '/user/two-factor-authentication',
  'two-factor.confirm': '/user/confirmed-two-factor-authentication',
  'two-factor.qr-code': '/user/two-factor-qr-code',
  'two-factor.secret-key': '/user/two-factor-secret-key',
  'two-factor.recovery-codes': '/user/two-factor-recovery-codes',
  'two-factor.regenerate-recovery-codes': '/user/two-factor-recovery-codes',
  'passkey.login-options': '/passkeys/login/options',
  'passkey.login': '/passkeys/login',
  'passkey.confirm-options': '/passkeys/confirm/options',
  'passkey.confirm': '/passkeys/confirm',
  'passkey.registration-options': '/user/passkeys/options',
  'passkey.store': '/user/passkeys',
  'passkey.destroy': '/user/passkeys/{passkey}',
  'profile.show': '/user/profile',
  'user-profile-information.update': '/user/profile-information',
  'user-password.update': '/user/password',
  'other-browser-sessions.destroy': '/user/other-browser-sessions',
  'current-user-photo.destroy': '/user/profile-photo',
  'current-user.destroy': '/user',
  'api-tokens.index': '/user/api-tokens',
  'api-tokens.store': '/user/api-tokens',
  'api-tokens.update': '/user/api-tokens/{token}',
  'api-tokens.destroy': '/user/api-tokens/{token}',
  'teams.create': '/teams/create',
  'teams.store': '/teams',
  'teams.show': '/teams/{team}',
  'teams.update': '/teams/{team}',
  'teams.destroy': '/teams/{team}',
  'current-team.update': '/current-team',
  'team-members.store': '/teams/{team}/members',
  'team-members.update': '/teams/{team}/members/{user}',
  'team-members.destroy': '/teams/{team}/members/{user}',
  'team-invitations.accept': '/team-invitations/{invitation}',
  'team-invitations.destroy': '/team-invitations/{invitation}',
  'terms.show': '/terms-of-service',
  'policy.show': '/privacy-policy',
} as const;

export type RouteName = keyof typeof routes;

type Param = string | number | { id: string | number };

export type RouteParams = Param | Param[] | Record<string, Param>;

export interface Router {
  current: (name?: RouteName) => boolean;
}

function paramValue(param: Param): string {
  return encodeURIComponent(
    String(typeof param === 'object' ? param.id : param),
  );
}

function url(name: RouteName, params?: RouteParams): string {
  const path: string = routes[name];
  const names = [...path.matchAll(/\{(\w+)\}/g)].map((match) => match[1]);

  if (names.length === 0) {
    return path;
  }

  const values: Record<string, Param> =
    params === undefined
      ? {}
      : Array.isArray(params) ||
          typeof params !== 'object' ||
          (names.length === 1 && 'id' in params && !(names[0] in params))
        ? Object.fromEntries(
            (Array.isArray(params) ? params : [params as Param]).map(
              (value, i) => [names[i], value],
            ),
          )
        : (params as Record<string, Param>);

  return names.reduce((built, param) => {
    if (values[param] === undefined) {
      throw new Error(`The ${name} route needs a "${param}" parameter.`);
    }

    return built.replace(`{${param}}`, paramValue(values[param]));
  }, path);
}

function currentPath(): string {
  return typeof window === 'undefined' ? '' : window.location.pathname;
}

export function route(): Router;
export function route(name: RouteName, params?: RouteParams): string;
export function route(name?: RouteName, params?: RouteParams): string | Router {
  if (name === undefined) {
    return {
      current(name?: RouteName) {
        if (name === undefined) {
          return false;
        }

        const pattern = routes[name].replace(/\{\w+\}/g, '[^/]+');

        return new RegExp(`^${pattern}$`).test(currentPath());
      },
    };
  }

  return url(name, params);
}
