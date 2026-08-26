// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import {Text, View} from 'react-native';
import {useApp} from '../state/AppContext';
import {ago} from '../utils/reliability.mjs';
import {Badge, Card} from './UI';
import {FlowProgress} from './FlowProgress';
export function EventCard({event,onPress,style}){const {C}=useApp();return <Card onPress={onPress} style={[{padding:16},style]}><View style={{flexDirection:'row',justifyContent:'space-between',alignItems:'flex-start',gap:12}}><View style={{flex:1}}><Text numberOfLines={1} style={{color:C.text,fontSize:15,fontWeight:'800'}}>{event.type}</Text><Text numberOfLines={1} style={{color:C.muted,fontSize:12,marginTop:4}}>{event.source}</Text></View><Badge state={event.state}/></View><View style={{marginTop:17}}><FlowProgress state={event.state} compact/></View><View style={{flexDirection:'row',justifyContent:'space-between',marginTop:13}}><Text style={{color:event.severity==='critical'?C.red:event.severity==='high'?C.amber:C.muted,fontSize:10,fontWeight:'900',textTransform:'uppercase',letterSpacing:.8}}>{event.severity}</Text><Text style={{color:C.muted2,fontSize:10}}>{ago(event.updated_at||event.accepted_at)}</Text></View></Card>}
