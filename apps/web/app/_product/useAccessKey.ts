'use client';
import { useEffect, useState } from 'react';
import { accessKey } from './client';
export function useAccessKey() {
  const state = useState('');
  useEffect(() => { state[1](accessKey()); }, []);
  return state;
}
