# A delivery mission with some wiring mistakes, to show reachability warnings.
Modules:
    "github.com/cmusatyalab/steeleagle/sdk" => "/home/xianglic/Documents/steeleagle/sdk"
    "github.com/cmusatyalab/steeleagle/api/go" => "/home/xianglic/Documents/steeleagle/api/go"
Imports:
    "github.com/cmusatyalab/steeleagle/sdk/dsl/actions"
    "github.com/cmusatyalab/steeleagle/sdk/dsl/events"
    "github.com/cmusatyalab/steeleagle/sdk/dsl/datatypes"
Data:
    datatypes.GlobalPosition dropoff(Latitude=40.4433, Longitude=-79.9436, Altitude=20.0, Heading=0.0)
Actions:
    actions.TakeOff takeoff(Altitude=10.0)
    actions.GoToGlobalPosition fly(Position=dropoff)
    actions.Wait hover(Duration=5.0)
    actions.Land land()
    actions.ReturnToHome rth()
    actions.Hold emergency()
    actions.Land slowland()
Events:
    events.Battery lowbatt(Comparator=LessOrEqual)
    events.TimeElapsed timeout(Duration=300.0)
    events.Satellites gpslost(Comparator=LessOrEqual)
Mission:
Start takeoff
During takeoff:
    done -> fly
During fly:
    done    -> hover
    lowbatt -> rth
During hover:
    done -> land
During emergency:
    timeout -> slowland
