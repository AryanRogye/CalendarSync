
import { memo, useCallback, useState } from 'react'
import type { CSSProperties, ReactNode } from 'react'

export type AppProps = {
    title?: string
}

type ButtonProps = {
    children: ReactNode
    onClick?: () => void
    type?: 'button' | 'submit' | 'reset'
}

const Button = memo(function Button({ children, onClick, type = 'button' }: ButtonProps) {
    return (
        <button type={type} onClick={onClick}>
            {children}
        </button>
    )
})

const App = ({ title = 'React App' }: AppProps) => {
    const [count, setCount] = useState(0)
    const increment = useCallback(() => setCount((c) => c + 1), [])

    return (
        <div style={containerStyle}>
            <header style={headerStyle}>
                <h1>{title}</h1>
            </header>
            <main>
                <p>Welcome. Start building your UI here.</p>
                <section>
                    <h2>Example</h2>
                    <p aria-live="polite">Count: {count}</p>
                    <Button onClick={increment}>Increment</Button>
                </section>
            </main>
            <footer style={footerStyle}>
                <small>© {new Date().getFullYear()}</small>
            </footer>
        </div>
    )
}

const containerStyle: CSSProperties = {
    padding: 16,
    margin: '0 auto',
    maxWidth: 720,
}

const headerStyle: CSSProperties = {
    marginBottom: 16,
}

const footerStyle: CSSProperties = {
    marginTop: 24,
    color: '#6b7280',
}

export default App
