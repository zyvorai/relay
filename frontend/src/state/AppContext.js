import React, {createContext, useCallback, useContext, useEffect, useMemo, useRef, useState} from 'react';
import {api} from '../api/client';
const AppContext=createContext(null);
export function AppProvider({children}){
  const [session,setSession]=useState(null);const [screen,setScreen]=useState('dashboard');const [selectedEvent,setSelectedEvent]=useState(null);const [dashboard,setDashboard]=useState(null);const [events,setEvents]=useState([]);const [policies,setPolicies]=useState([]);const [providers,setProviders]=useState([]);const [loading,setLoading]=useState(false);const [error,setError]=useState('');const timer=useRef(null);
  const login=useCallback(async(username,password)=>{setLoading(true);setError('');try{const x=await api.login(username,password);api.setToken(x.token);setSession({...x.user,token:x.token});return true}catch(e){setError(e.message);return false}finally{setLoading(false)}},[]);
  const logout=useCallback(()=>{api.setToken('');setSession(null);setScreen('dashboard');setSelectedEvent(null)},[]);
  const refresh=useCallback(async()=>{if(!session)return;try{const [d,ev,po,pr]=await Promise.all([api.dashboard(),api.events(),api.policies(),api.providers()]);setDashboard(d);setEvents(ev.items||[]);setPolicies(po.items||[]);setProviders(pr.items||[]);setError('')}catch(e){setError(e.message)}},[session]);
  const openEvent=useCallback(async(id)=>{try{setLoading(true);const x=await api.event(id);setSelectedEvent(x);setScreen('event-detail')}catch(e){setError(e.message)}finally{setLoading(false)}},[]);
  const ack=useCallback(async(id,decision)=>{try{setLoading(true);await api.ack(id,decision,decision==='approve'?'Approved from Relay console':'Acknowledged from Relay console');await refresh();await openEvent(id)}catch(e){setError(e.message)}finally{setLoading(false)}},[refresh,openEvent]);
  const execute=useCallback(async(id)=>{try{setLoading(true);await api.action(id);await refresh();await openEvent(id)}catch(e){setError(e.message)}finally{setLoading(false)}},[refresh,openEvent]);
  const simulate=useCallback(async(name)=>{try{setLoading(true);const x=await api.simulate(name);await refresh();if(x?.event?.id)await openEvent(x.event.id);return x}catch(e){setError(e.message)}finally{setLoading(false)}},[refresh,openEvent]);
  useEffect(()=>{if(!session)return;refresh();timer.current=setInterval(refresh,3000);return()=>clearInterval(timer.current)},[session,refresh]);
  const value=useMemo(()=>({session,screen,setScreen,selectedEvent,setSelectedEvent,dashboard,events,policies,providers,loading,error,setError,login,logout,refresh,openEvent,ack,execute,simulate}),[session,screen,selectedEvent,dashboard,events,policies,providers,loading,error,login,logout,refresh,openEvent,ack,execute,simulate]);
  return <AppContext.Provider value={value}>{children}</AppContext.Provider>
}
export function useApp(){return useContext(AppContext)}
