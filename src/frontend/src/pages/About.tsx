export default function About() {
  return (
    <div className="mx-auto max-w-5xl px-4 py-8">
      <div className="mt-16 mb-4 flex flex-col items-baseline justify-between">
        <h1>About</h1>
        <p className="mb-2">This project is made by:</p>
        <div className="w-full overflow-x-auto">
          <table className="w-full table-auto border-separate border-spacing-y-2 text-left font-medium bg-white/5 rounded-lg">
            <tbody className="**:px-4 **:py-2">
              <tr>
                <td>13524034</td>
                <td>Jason Edward Salim</td>
                <td>Frontend & DevOps</td>
              </tr>
              <tr>
                <td>13524037</td>
                <td>Nicholas Wise Saragih Sumbayak</td>
                <td>Backend Developer</td>
              </tr>
              <tr>
                <td>13524068</td>
                <td>Athilla Zaidan Zidna Fann</td>
                <td>Documentation & QA</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
