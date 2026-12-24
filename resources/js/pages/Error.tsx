import { Head, Link } from '@inertiajs/react';
import React from 'react';

interface Props {
  error: {
    status: number;
    message: string;
  };
}

export default function Error({ error }: Props) {
  return (
    <>
      <Head title={`${error.status} ${error.message}`} />

      <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-gray-100 p-6 text-center text-gray-900 dark:bg-gray-900 dark:text-gray-100">
        <h1 className="text-6xl font-semibold">{error.status}</h1>
        <p>{error.message}</p>
        <Link className="p-3 underline underline-offset-4" href="/">
          Go home
        </Link>
      </div>
    </>
  );
}
