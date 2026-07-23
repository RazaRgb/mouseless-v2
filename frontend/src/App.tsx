import { Events, Window, WML} from "@wailsio/runtime";
import { useEffect, useState } from "react";

//import {Reset, UpdateBounds, ListenForInputs} from "../bindings/changeme/src/services/boundsservice.js"

import {GetBounds, ListenForInputs, Reset} from "../bindings/changeme/src/services/boundsservice.ts"
import {Bounds} from "../bindings/changeme/src/services/models.ts"

async function boundsUpdate(setBounds: React.Dispatch<React.SetStateAction<Bounds>>){
  try {
    const data = await GetBounds()
    setBounds(data)
  } catch (err) {
    console.error(err)
  }

  //GetBounds().then( (data)=> {
  //  setBounds(data)
  //}).catch((err)=>{
  //    console.error(err)
  //  })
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

  return (
    <>
      <main className="container">
        <div className='bounds' style={{
          top:bounds.Mini.Y,
          left: bounds.Mini.X, 
          width: (bounds.Maxi.X - bounds.Mini.X),
          height: (bounds.Maxi.Y - bounds.Mini.Y),
          backgroundColor: "transparent"
        }}>
          <div className="cursor" style={{
            height: 10,
            width: 1,

            position: "absolute",
            alignSelf: "center",
            justifySelf: "center",

          }}>
          </div>
          <div className="cursor" style={{
            height: 1,
            width: 10,

            position: "absolute",
            alignSelf: "center",
            justifySelf: "center",

          }}>
          </div>

          <div className="guides V">
          </div>
          <div className="guides H">
          </div>



          <div className="cursor" style={{
            height: 3,
            width: 10,

            position: "absolute",
            alignSelf: "end",
            justifySelf: "end",
          }}>
          </div>
          <div className="cursor" style={{
            height: 10,
            width: 3,

            position: "absolute",
            alignSelf: "end",
            justifySelf: "end",
          }}>
          </div>


          <div className="cursor" style={{
            height: 3,
            width: 10,

            position: "absolute",
            alignSelf: "end",
            justifySelf: "start",
          }}>
          </div>
          <div className="cursor" style={{
            height: 10,
            width: 3,

            position: "absolute",
            alignSelf: "end",
            justifySelf: "start",
          }}>
          </div>


          <div className="cursor" style={{
            height: 3,
            width: 10,

            position: "absolute",
            alignSelf: "start",
            justifySelf: "end",
          }}>
          </div>
          <div className="cursor" style={{
            height: 10,
            width: 3,

            position: "absolute",
            alignSelf: "start",
            justifySelf: "end",
          }}>
          </div>

          <div className="cursor" style={{
            height: 3,
            width: 10,

            position: "absolute",
            alignSelf: "start",
            justifySelf: "start",
          }}>
          </div>
          <div className="cursor" style={{
            height: 10,
            width: 3,

            position: "absolute",
            alignSelf: "start",
            justifySelf: "start",
          }}>
          </div>

        </div>
      </main>
    </>
  )
}

export default App

