import { Button } from "../../components/ui/button"

export default function NotFound() {
    return (
        <>
            <div className="w-full h-screen flex justify-center items-center flex-col" >
                <h1 className="text-lg font-medium" >
                    page not found
                </h1>
                <Button className="w-32" onClick={() => { history.back() }}>
                    Go back
                </Button>
            </div>
        </>
    )
}