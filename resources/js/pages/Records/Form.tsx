import { customView } from '@/records/custom';
import Stock, { type Props } from '@/records/stock/Form';

/** The screen of a table's records: its own in pages/Custom/<slug>/Form.tsx when there is one, else the stock one. */
export default function Form(props: Props) {
    const Custom = customView<Props>('Form', props.bread.slug);

    return Custom ? <Custom {...props} /> : <Stock {...props} />;
}
