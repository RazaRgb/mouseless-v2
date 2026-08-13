import { Events, Window, WML} from "@wailsio/runtime";
import { useEffect, useState } from "react";

import {GetBounds, ListenForInputs, Reset} from "../bindings/changeme/src/services/boundsservice.ts"
import {Bounds} from "../bindings/changeme/src/services/models.ts"

async function boundsUpdate(setBounds: React.Dispatch<React.SetStateAction<Bounds>>){
  try {
    const data = await GetBounds()
    setBounds(data)
  } catch (err) {
    console.error(err)
  }
}

function App() {

  const [bounds, setBounds] = useState<Bounds>({
    Mini: {X:0, Y:0},
    Maxi: {X:0, Y:0},
    Centre: {X:0, Y:0}
  })

  useEffect( () => {
    ListenForInputs()
    boundsUpdate(setBounds)
  }, [])
  

  useEffect(() => {
    var can1 = Events.On('Engage', async (val:any) => {
      const engaged = Boolean(val?.data)
      if (engaged) {
        await Reset()
        await boundsUpdate(setBounds)
        Window.Show()
      } else {
        Window.Hide()
      }
    });

    var can2 = Events.On('Update', (val: any) => {
      boundsUpdate(setBounds)
    });

    var can3 = Events.On('Done', (val: any) => {
      Window.Hide()
    });

    var can4 = Events.On('Drag', (val: any) => {
      var down = Boolean(val?.data)
      boundsUpdate(setBounds)
      if (down) {
        Reset()
      } else {
        Window.Hide()
      }
    });



    // Reload WML so it picks up the wml tags
    WML.Reload();
    return ( ()=>{
      can1()
      can2()
      can3()
      can4()
    })
  }, []);


  const RETICLE_POSITIONS = [
    { align: 'center', justify: 'center' },
    { align: 'start',  justify: 'start' },
    { align: 'start',  justify: 'end' },
    { align: 'end',    justify: 'start' },
    { align: 'end',    justify: 'end' },
  ];


  return (
    <main className="container">
      <div
        className="bounds"
        style={{
          top: bounds.Mini.Y,
          left: bounds.Mini.X,
          width: bounds.Maxi.X - bounds.Mini.X,
          height: bounds.Maxi.Y - bounds.Mini.Y,
          backgroundColor: 'transparent',
        }}
      >
        <div className="guides V" />
        <div className="guides H" />

        {RETICLE_POSITIONS.map(({ align, justify }, i) => (
          <div key={i} style={{ display: 'contents' }}>
            <div className="cursor" style={{ position: 'absolute', height: 14, width: 2, alignSelf: align, justifySelf: justify }} />
            <div className="cursor" style={{ position: 'absolute', height: 2, width: 14, alignSelf: align, justifySelf: justify }} />
            <div className="cursorBlack" style={{ position: 'absolute', height: 2, width: 8, alignSelf: align, justifySelf: justify}} />
            <div className="cursorBlack" style={{ position: 'absolute', height: 8, width: 2, alignSelf: align, justifySelf: justify}} />
          </div>
        ))}

        <div className="red_dot" />
      </div>
    </main>
  );
}

export default App

